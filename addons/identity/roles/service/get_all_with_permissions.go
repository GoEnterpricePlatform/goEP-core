package service

import (
	"context"

	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	roleDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/domain"
	sharedDomain "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (s *Service) GetAllWithPermissions(ctx context.Context) ([]*roleDomain.Role, error) {
	roles, err := s.RoleRepo.FindAll(ctx)
	if err != nil {
		return nil, sharedDomain.ManageError(err, "error getting all roles")
	}
	permissions, err := s.PermissionRepo.FindAll(ctx)
	if err != nil {
		return nil, sharedDomain.ManageError(err, "error getting all permissions")
	}
	permissionsByID := make(map[string]*permissionDomain.Permission, len(permissions))
	for _, permission := range permissions {
		if permission != nil {
			permissionsByID[permission.ID] = permission
		}
	}
	for _, role := range roles {
		if role == nil {
			continue
		}
		role.Permissions = make([]*permissionDomain.Permission, 0, len(role.PermissionIDs))
		for _, permissionID := range role.PermissionIDs {
			if permission := permissionsByID[permissionID]; permission != nil {
				role.Permissions = append(role.Permissions, permission)
			}
		}
	}
	return roles, nil
}
