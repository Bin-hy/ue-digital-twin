package biz

import (
	"context"
	"time"
)

type Position struct {
	ID        uint      `gorm:"primaryKey;column:ID" json:"id"`
	Latitude  float64   `gorm:"->;column:Latitude" json:"latitude"`   // Read-only from generated column
	Longitude float64   `gorm:"->;column:Longitude" json:"longitude"` // Read-only from generated column
	Altitude  float64   `gorm:"column:Altitude" json:"altitude"`      // Altitude in meters
	CreatedAt time.Time `gorm:"column:CreatedAt" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:UpdatedAt" json:"updated_at"`
}

func (Position) TableName() string {
	return "Positions"
}

type UserExtra struct {
	UserID     uint      `gorm:"primaryKey;column:UserID" json:"user_id"`
	PositionId uint      `gorm:"column:PositionId" json:"position_id"`
	CreatedAt  time.Time `gorm:"column:CreatedAt" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:UpdatedAt" json:"updated_at"`
}

func (UserExtra) TableName() string {
	return "UserExtra"
}

type PositionRepo interface {
	GetPosition(ctx context.Context, id uint) (*Position, error)
	CreatePosition(ctx context.Context, lat, lng, alt float64) (*Position, error)
	UpdatePosition(ctx context.Context, id uint, lat, lng, alt float64) error
	// GetUserPosition gets the position for a user
	GetUserPosition(ctx context.Context, userID uint) (*Position, error)
}

type UserExtraRepo interface {
	GetUserExtra(ctx context.Context, userID uint) (*UserExtra, error)
	CreateUserExtra(ctx context.Context, userExtra *UserExtra) error
	UpdateUserExtra(ctx context.Context, userExtra *UserExtra) error
}
