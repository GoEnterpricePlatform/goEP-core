package service

import (
	"context"

	roleCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/core"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/domain"
	sharedD "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (s *Service) Update(ctx context.Context, id string, role *domain.Role) error {
	if role == nil {
		return sharedD.NewAppError(sharedD.ErrCodeInvalidParams, "role is required")
	}
	if err := (roleCore.UpdateRoleReq{Name: role.Name}).Validate(); err != nil {
		return err
	}
	err := s.RoleRepo.Update(ctx, id, role)
	if err != nil {
		return sharedD.ManageError(err, "error updating role")
	}
	return nil
}
