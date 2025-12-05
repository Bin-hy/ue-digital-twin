package ws

import (
	"context"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type Client struct {
	conn *websocket.Conn
	send chan []byte
}

type Hub struct {
	logger *zap.Logger
	mu     sync.RWMutex
	conns  map[*Client]struct{}
	reg    chan *Client
	unreg  chan *Client
	bcast  chan []byte
}

func New(logger *zap.Logger) *Hub {
	return &Hub{logger: logger, conns: make(map[*Client]struct{}), reg: make(chan *Client), unreg: make(chan *Client), bcast: make(chan []byte)}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.reg:
			h.mu.Lock()
			h.conns[c] = struct{}{}
			h.mu.Unlock()
		case c := <-h.unreg:
			h.mu.Lock()
			if _, ok := h.conns[c]; ok {
				delete(h.conns, c)
				close(c.send)
				_ = c.conn.Close()
			}
			h.mu.Unlock()
		case m := <-h.bcast:
			h.mu.RLock()
			for c := range h.conns {
				select {
				case c.send <- m:
				default:
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) Register(c *Client)   { h.reg <- c }
func (h *Hub) Unregister(c *Client) { h.unreg <- c }
func (h *Hub) Broadcast(m []byte)   { h.bcast <- m }

func Start(lc fx.Lifecycle, h *Hub, logger *zap.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go h.Run()
			return nil
		},
		OnStop: func(context.Context) error {
			h.mu.Lock()
			for c := range h.conns {
				close(c.send)
				_ = c.conn.Close()
			}
			h.conns = make(map[*Client]struct{})
			h.mu.Unlock()
			return nil
		},
	})
}

func (c *Client) readLoop(h *Hub) {
	c.conn.SetReadLimit(1 << 20)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error { c.conn.SetReadDeadline(time.Now().Add(60 * time.Second)); return nil })
	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		h.Broadcast(msg)
	}
	h.Unregister(c)
}

func (c *Client) writeLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case m, ok := <-c.send:
			if !ok {
				return
			}
			_ = c.conn.WriteMessage(websocket.TextMessage, m)
		case <-ticker.C:
			_ = c.conn.WriteMessage(websocket.PingMessage, nil)
		}
	}
}

func NewClient(conn *websocket.Conn) *Client {
	return &Client{conn: conn, send: make(chan []byte, 256)}
}
func (c *Client) Start(h *Hub) { go c.readLoop(h); go c.writeLoop() }
