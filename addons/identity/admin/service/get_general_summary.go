package service

import (
	"context"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	userPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
)

func (s *Service) GetGeneralSummary(ctx context.Context) (*identityCore.GeneralSummary, error) {
	_, total, err := s.UserRepo.List(ctx, userPort.UserFilter{Limit: 1})
	if err != nil {
		return nil, err
	}
	active := true
	_, activeTotal, err := s.UserRepo.List(ctx, userPort.UserFilter{Active: &active, Limit: 1})
	if err != nil {
		return nil, err
	}
	roles, err := s.RoleRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	permissions, err := s.PermissionRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	return &identityCore.GeneralSummary{
		TotalUsers: total, ActiveUsers: activeTotal, InactiveUsers: total - activeTotal,
		RoleCount: len(roles), PermissionCount: len(permissions),
	}, nil
}
