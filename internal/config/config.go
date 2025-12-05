package config

import (
	"os"
	"time"

	"github.com/spf13/viper"
)

type App struct {
	Name string
	Env  string
}

type Server struct {
	Addr           string
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	MaxHeaderBytes int
}

type TLS struct {
	Enabled  bool
	CertFile string
	KeyFile  string
}

type RateLimit struct {
	Enabled bool
	Rps     float64
	Burst   int
}

type Log struct {
	Level      string
	Encoding   string
	File       string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool
}

type CORS struct {
	AllowOrigins     []string
	AllowMethods     []string
	AllowHeaders     []string
	AllowCredentials bool
}

type Timeout struct {
	Enabled  bool
	Duration time.Duration
}

type Metrics struct {
	Enabled bool
}

type Pprof struct {
	Enabled bool
}

type Database struct {
	Driver          string
	Dsn             string
	MaxOpen         int
	MaxIdle         int
	ConnMaxLifetime time.Duration
}

type Redis struct {
	Addr     string
	Password string
	DB       int
	PoolSize int
}

type Auth struct {
	JwtSecret string
	Issuer    string
	Expiry    time.Duration
}

type Config struct {
	App       App
	Server    Server
	TLS       TLS
	RateLimit RateLimit
	Log       Log
	CORS      CORS
	Timeout   Timeout
	Metrics   Metrics
	Pprof     Pprof
	Database  Database
	Redis     Redis
	Auth      Auth
}

func Load() *Config {
	vp := viper.New()
	vp.SetConfigType("toml")
	vp.SetDefault("app.name", "ue-digital-twin")
	vp.SetDefault("app.env", "dev")
	vp.SetDefault("server.addr", ":8080")
	vp.SetDefault("server.readTimeout", "5s")
	vp.SetDefault("server.writeTimeout", "10s")
	vp.SetDefault("server.maxHeaderBytes", 1048576)
	vp.SetDefault("rateLimit.enabled", true)
	vp.SetDefault("rateLimit.rps", 1000.0)
	vp.SetDefault("rateLimit.burst", 2000)
	vp.SetDefault("log.level", "info")
	vp.SetDefault("log.encoding", "json")
	vp.SetDefault("log.file", "logs/app.log")
	vp.SetDefault("log.maxSize", 100)
	vp.SetDefault("log.maxBackups", 7)
	vp.SetDefault("log.maxAge", 30)
	vp.SetDefault("log.compress", true)
	vp.SetDefault("cors.allowOrigins", []string{"*"})
	vp.SetDefault("cors.allowMethods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	vp.SetDefault("cors.allowHeaders", []string{"*"})
	vp.SetDefault("cors.allowCredentials", true)
	vp.SetDefault("timeout.enabled", true)
	vp.SetDefault("timeout.duration", "5s")
	vp.SetDefault("metrics.enabled", true)
	vp.SetDefault("pprof.enabled", true)
	vp.SetDefault("server.tls.enabled", false)
	vp.SetDefault("server.tls.certFile", "")
	vp.SetDefault("server.tls.keyFile", "")
	vp.SetDefault("database.driver", "postgres")
	vp.SetDefault("database.dsn", "host=127.0.0.1 user=postgres password=postgres dbname=uedt port=5432 sslmode=disable TimeZone=UTC")
	vp.SetDefault("database.maxOpen", 50)
	vp.SetDefault("database.maxIdle", 25)
	vp.SetDefault("database.connMaxLifetime", "300s")
	vp.SetDefault("redis.addr", "127.0.0.1:6379")
	vp.SetDefault("redis.password", "")
	vp.SetDefault("redis.db", 0)
	vp.SetDefault("redis.poolSize", 50)
	vp.SetDefault("auth.jwtSecret", "change_me")
	vp.SetDefault("auth.issuer", "ue-digital-twin")
	vp.SetDefault("auth.expiry", "24h")

	p := os.Getenv("CONFIG_PATH")
	if p != "" {
		vp.SetConfigFile(p)
	} else {
		vp.AddConfigPath("configs")
		vp.SetConfigName("config")
	}
	_ = vp.ReadInConfig()

	var c Config
	_ = vp.Unmarshal(&c)
	return &c
}
