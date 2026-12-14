package service

import (
	"context"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/domain"
)

func (s *Service) Get(ctx context.Context, userID string) (*domain.User, error) {
	return s.UserRepo.Find(ctx, userID)
}
