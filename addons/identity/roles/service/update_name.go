package service

import (
	"context"

	roleCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/core"
	roleDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/domain"
	sharedDomain "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (s *Service) UpdateName(ctx context.Context, id, name string) (*roleDomain.Role, error) {
	if id == "" {
		return nil, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "missing role id")
	}
	if err := (roleCore.UpdateRoleReq{Name: name}).Validate(); err != nil {
		return nil, err
	}
	role, err := s.RoleRepo.Find(ctx, id)
	if err != nil {
		return nil, sharedDomain.ManageError(err, "error loading role before update")
	}
	if role == nil {
		return nil, sharedDomain.NewAppError(sharedDomain.ErrCodeNotFound, "role not found")
	}
	role.Name = name
	if err := s.RoleRepo.Update(ctx, id, role); err != nil {
		return nil, sharedDomain.ManageError(err, "error updating role")
	}
	permissions, err := s.PermissionRepo.FindByIDs(ctx, role.PermissionIDs)
	if err != nil {
		return nil, sharedDomain.ManageError(err, "error loading role permissions after update")
	}
	role.Permissions = permissions
	return role, nil
}
