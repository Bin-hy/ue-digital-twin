package service

import (
	"github.com/Bin-hy/ue-server/internal/biz"
)

type Service struct {
	userRepo      biz.UserRepo
	positionRepo  biz.PositionRepo
	userExtraRepo biz.UserExtraRepo
}

func NewService(userRepo biz.UserRepo, positionRepo biz.PositionRepo, userExtraRepo biz.UserExtraRepo) *Service {
	return &Service{
		userRepo:      userRepo,
		positionRepo:  positionRepo,
		userExtraRepo: userExtraRepo,
	}
}
