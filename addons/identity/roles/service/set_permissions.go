package service

import (
	"context"

	sharedD "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
	sharedDomain "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (s *Service) SetPermissions(ctx context.Context, id string, permissionIDs []string) ([]string, error) {
	if id == "" {
		return nil, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "missing role id")
	}
	if _, err := s.RoleRepo.Find(ctx, id); err != nil {
		return nil, sharedD.ManageError(err, "error loading role before permission assignment")
	}
	uniqueIDs := make([]string, 0, len(permissionIDs))
	seen := make(map[string]struct{}, len(permissionIDs))
	for _, permissionID := range permissionIDs {
		if _, exists := seen[permissionID]; exists {
			continue
		}
		seen[permissionID] = struct{}{}
		uniqueIDs = append(uniqueIDs, permissionID)
	}
	permissions, err := s.PermissionRepo.FindByIDs(ctx, uniqueIDs)
	if err != nil {
		return nil, sharedD.ManageError(err, "error validating role permissions")
	}
	if len(permissions) != len(uniqueIDs) {
		return nil, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "invalid permission")
	}
	if err := s.RoleRepo.SetPermissions(ctx, id, uniqueIDs); err != nil {
		return nil, sharedD.ManageError(err, "error updating role permissions")
	}
	return uniqueIDs, nil
}
