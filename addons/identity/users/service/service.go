package service

import (
	"context"
	"time"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
)

var _ port.UserSrv = &Service{}

type Service struct {
	UserRepo    port.UserRepo
	UserFileStg port.UserFileStg
	MdlName     string
}

func (s *Service) List(ctx context.Context, filter port.UserFilter) ([]*domain.User, int, error) {
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 10
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	return s.UserRepo.List(ctx, filter)
}

func (s *Service) Get(ctx context.Context, userID string) (*domain.User, error) {
	return s.UserRepo.Find(ctx, userID)
}

func (s *Service) SetActive(ctx context.Context, userID string, active bool) error {
	return s.UserRepo.UpdateActive(ctx, userID, active, time.Now().UTC())
}

func (s *Service) SetRoles(ctx context.Context, userID string, roleIDs []string) error {
	return s.UserRepo.UpdateRoles(ctx, userID, roleIDs, time.Now().UTC())
}

func NewUserSrv(userRepo port.UserRepo, userFileStg port.UserFileStg, mdlName string) *Service {
	return &Service{
		UserRepo:    userRepo,
		UserFileStg: userFileStg,
		MdlName:     mdlName,
	}
}
