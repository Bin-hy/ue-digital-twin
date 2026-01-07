package data

import (
	"context"
	"fmt"

	"github.com/Bin-hy/ue-server/internal/biz"
	"gorm.io/gorm"
)

type positionRepo struct{}

func NewPositionRepo() biz.PositionRepo {
	return &positionRepo{}
}

func (r *positionRepo) GetPosition(ctx context.Context, id uint) (*biz.Position, error) {
	var p biz.Position
	if err := DB.WithContext(ctx).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *positionRepo) CreatePosition(ctx context.Context, lat, lng, alt float64) (*biz.Position, error) {
	// WKT format: POINT(lat lng) - MySQL 8.0 SRID 4326 uses Lat-Long order
	pointStr := fmt.Sprintf("POINT(%f %f)", lat, lng)
	query := "INSERT INTO `Positions` (Location, Altitude) VALUES (ST_PointFromText(?, 4326), ?)"

	if err := DB.WithContext(ctx).Exec(query, pointStr, alt).Error; err != nil {
		return nil, err
	}

	// Fetch the last inserted ID.
	// Note: This is not safe for high concurrency, but acceptable for V1 MVP.
	var result biz.Position
	if err := DB.WithContext(ctx).Last(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *positionRepo) UpdatePosition(ctx context.Context, id uint, lat, lng, alt float64) error {
	pointStr := fmt.Sprintf("POINT(%f %f)", lat, lng)
	return DB.WithContext(ctx).Model(&biz.Position{}).Where("ID = ?", id).Updates(map[string]interface{}{
		"Location": gorm.Expr("ST_PointFromText(?, 4326)", pointStr),
		"Altitude": alt,
	}).Error
}

func (r *positionRepo) GetUserPosition(ctx context.Context, userID uint) (*biz.Position, error) {
	var p biz.Position
	// Join UserExtra and Positions
	err := DB.WithContext(ctx).Table("Positions").
		Joins("JOIN UserExtra ON UserExtra.PositionId = Positions.ID").
		Where("UserExtra.UserID = ?", userID).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

type userExtraRepo struct{}

func NewUserExtraRepo() biz.UserExtraRepo {
	return &userExtraRepo{}
}

func (r *userExtraRepo) GetUserExtra(ctx context.Context, userID uint) (*biz.UserExtra, error) {
	var ue biz.UserExtra
	if err := DB.WithContext(ctx).Where("UserID = ?", userID).First(&ue).Error; err != nil {
		return nil, err
	}
	return &ue, nil
}

func (r *userExtraRepo) CreateUserExtra(ctx context.Context, userExtra *biz.UserExtra) error {
	return DB.WithContext(ctx).Create(userExtra).Error
}

func (r *userExtraRepo) UpdateUserExtra(ctx context.Context, userExtra *biz.UserExtra) error {
	return DB.WithContext(ctx).Save(userExtra).Error
}
