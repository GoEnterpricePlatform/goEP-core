package service

import (
	"context"

	roleCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/core"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/domain"
	sharedD "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (s *Service) Create(ctx context.Context, role *domain.Role) error {
	if role == nil {
		return sharedD.NewAppError(sharedD.ErrCodeInvalidParams, "role is required")
	}
	if err := (roleCore.CreateRoleReq{Name: role.Name}).Validate(); err != nil {
		return err
	}
	err := s.RoleRepo.Insert(ctx, role)
	if err != nil {
		return sharedD.ManageError(err, "error creating role")
	}

	return nil
}
