package service

import (
	"context"

	"github.com/Bin-hy/ue-server/internal/biz"
)

type UserLocationDTO struct {
	UserID    uint    `json:"user_id"`
	Nickname  string  `json:"nickname"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Altitude  float64 `json:"altitude"`
}

func (s *Service) GetOnlineUserLocations(ctx context.Context) ([]UserLocationDTO, error) {
	// 1. Get online users
	onlineStatuses, err := s.userRepo.ListOnlineUsers(ctx)
	if err != nil {
		return nil, err
	}

	var results []UserLocationDTO
	for _, status := range onlineStatuses {
		// 2. Get User Basic Info
		basic, err := s.userRepo.GetUserBasic(ctx, status.UserID)
		if err != nil {
			// Log error or skip? Skip for now.
			continue
		}

		// 3. Get Position
		position, err := s.positionRepo.GetUserPosition(ctx, status.UserID)
		if err != nil {
			continue
		}

		results = append(results, UserLocationDTO{
			UserID:    status.UserID,
			Nickname:  basic.Nickname,
			Latitude:  position.Latitude,
			Longitude: position.Longitude,
			Altitude:  position.Altitude,
		})
	}
	return results, nil
}

func (s *Service) GetUserBasic(ctx context.Context, userID uint) (*biz.UserBasic, error) {
	return s.userRepo.GetUserBasic(ctx, userID)
}

// UpdateLocation updates or creates location for a user
func (s *Service) UpdateLocation(ctx context.Context, userID uint, lat, lng, alt float64) error {
	// Update Online Status
	if err := s.userRepo.UpdateOnlineStatus(ctx, userID, true); err != nil {
		return err
	}

	// Check if user extra exists to find position ID
	userExtra, err := s.userExtraRepo.GetUserExtra(ctx, userID)
	if err != nil {
		// Assume user extra does not exist or error.
		// If record not found, create new position and user extra.
		// For simplicity, let's assume we create new if error (should check specific error type in real app)

		// Create Position
		pos, err := s.positionRepo.CreatePosition(ctx, lat, lng, alt)
		if err != nil {
			return err
		}

		// Create UserExtra
		err = s.userExtraRepo.CreateUserExtra(ctx, &biz.UserExtra{
			UserID:     userID,
			PositionId: pos.ID,
		})
		return err
	}

	// Update existing position
	return s.positionRepo.UpdatePosition(ctx, userExtra.PositionId, lat, lng, alt)
}

// Admin Service Methods

func (s *Service) ListUsers(ctx context.Context, page, pageSize int) ([]*biz.UserBasic, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize
	return s.userRepo.ListUserBasics(ctx, offset, pageSize)
}

func (s *Service) CreateUser(ctx context.Context, username, password string, basic *biz.UserBasic) error {
	user := &biz.User{
		Username: username,
		Password: password, // In real app, should hash password
	}
	return s.userRepo.CreateUser(ctx, user, basic)
}

func (s *Service) UpdateUserBasic(ctx context.Context, basic *biz.UserBasic) error {
	return s.userRepo.UpdateUserBasic(ctx, basic)
}

func (s *Service) DeleteUser(ctx context.Context, id uint) error {
	return s.userRepo.DeleteUser(ctx, id)
}

func (s *Service) UpdateUserStatus(ctx context.Context, userID uint, isOnline bool) error {
	return s.userRepo.UpdateOnlineStatus(ctx, userID, isOnline)
}
