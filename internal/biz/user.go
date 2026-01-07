package biz

import (
	"context"
	"time"
)

type User struct {
	ID        uint      `gorm:"primaryKey;column:ID" json:"id"`
	Username  string    `gorm:"column:Username" json:"username"`
	Password  string    `gorm:"column:Password" json:"-"`
	CreatedAt time.Time `gorm:"column:CreatedAt" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:UpdatedAt" json:"updated_at"`
}

func (User) TableName() string {
	return "User"
}

type UserBasic struct {
	UserID    uint      `gorm:"primaryKey;column:UserID" json:"user_id"`
	Nickname  string    `gorm:"column:Nickname" json:"nickname"`
	SCode     string    `gorm:"column:SCode" json:"s_code"`
	Gender    string    `gorm:"column:Gender" json:"gender"`
	Age       uint8     `gorm:"column:Age" json:"age"`
	CreatedAt time.Time `gorm:"column:CreatedAt" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:UpdatedAt" json:"updated_at"`
	Online    bool      `gorm:"-" json:"is_online"`
}

func (UserBasic) TableName() string {
	return "UserBasic"
}

type OnlineStatus struct {
	UserID    uint      `gorm:"primaryKey;column:UserID" json:"user_id"`
	IsOnline  bool      `gorm:"column:IsOnline" json:"is_online"`
	CreatedAt time.Time `gorm:"column:CreatedAt" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:UpdatedAt" json:"updated_at"`
}

func (OnlineStatus) TableName() string {
	return "OnlineStatus"
}

type UserRepo interface {
	GetUser(ctx context.Context, id uint) (*User, error)
	GetUserBasic(ctx context.Context, userID uint) (*UserBasic, error)
	ListOnlineUsers(ctx context.Context) ([]*OnlineStatus, error)
	UpdateOnlineStatus(ctx context.Context, userID uint, isOnline bool) error

	// Admin methods
	ListUserBasics(ctx context.Context, offset, limit int) ([]*UserBasic, int64, error)
	CreateUser(ctx context.Context, user *User, basic *UserBasic) error
	UpdateUserBasic(ctx context.Context, basic *UserBasic) error
	DeleteUser(ctx context.Context, id uint) error
}
