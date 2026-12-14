package service

import (
	"context"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
)

func (s *Service) List(ctx context.Context, filter port.UserFilter) ([]*domain.User, int, error) {
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 10
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	return s.UserRepo.List(ctx, filter)
}
