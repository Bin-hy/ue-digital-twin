package data

import (
	"context"

	"github.com/Bin-hy/ue-server/internal/biz"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type userRepo struct{}

func NewUserRepo() biz.UserRepo {
	return &userRepo{}
}

func (r *userRepo) GetUser(ctx context.Context, id uint) (*biz.User, error) {
	var user biz.User
	if err := DB.WithContext(ctx).First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) GetUserBasic(ctx context.Context, userID uint) (*biz.UserBasic, error) {
	var userBasic biz.UserBasic
	if err := DB.WithContext(ctx).Where("UserID = ?", userID).First(&userBasic).Error; err != nil {
		return nil, err
	}
	return &userBasic, nil
}

func (r *userRepo) ListOnlineUsers(ctx context.Context) ([]*biz.OnlineStatus, error) {
	var status []*biz.OnlineStatus
	if err := DB.WithContext(ctx).Where("IsOnline = ?", true).Find(&status).Error; err != nil {
		return nil, err
	}
	return status, nil
}

func (r *userRepo) UpdateOnlineStatus(ctx context.Context, userID uint, isOnline bool) error {
	return DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "UserID"}},
		DoUpdates: clause.AssignmentColumns([]string{"IsOnline", "UpdatedAt"}),
	}).Create(&biz.OnlineStatus{UserID: userID, IsOnline: isOnline}).Error
}

func (r *userRepo) ListUserBasics(ctx context.Context, offset, limit int) ([]*biz.UserBasic, int64, error) {
	var users []*biz.UserBasic
	var count int64
	if err := DB.WithContext(ctx).Model(&biz.UserBasic{}).Count(&count).Error; err != nil {
		return nil, 0, err
	}
	if err := DB.WithContext(ctx).Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	// Populate IsOnline
	if len(users) > 0 {
		var userIDs []uint
		for _, u := range users {
			userIDs = append(userIDs, u.UserID)
		}
		var statuses []*biz.OnlineStatus
		if err := DB.WithContext(ctx).Where("UserID IN ?", userIDs).Find(&statuses).Error; err != nil {
			return nil, 0, err
		}

		statusMap := make(map[uint]bool)
		for _, s := range statuses {
			statusMap[s.UserID] = s.IsOnline
		}

		for _, u := range users {
			if isOnline, ok := statusMap[u.UserID]; ok {
				u.Online = isOnline
			} else {
				u.Online = false
			}
		}
	}

	return users, count, nil
}

func (r *userRepo) CreateUser(ctx context.Context, user *biz.User, basic *biz.UserBasic) error {
	return DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		basic.UserID = user.ID
		if err := tx.Create(basic).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *userRepo) UpdateUserBasic(ctx context.Context, basic *biz.UserBasic) error {
	return DB.WithContext(ctx).Model(basic).Updates(basic).Error
}

func (r *userRepo) DeleteUser(ctx context.Context, id uint) error {
	return DB.WithContext(ctx).Delete(&biz.User{}, id).Error
}
