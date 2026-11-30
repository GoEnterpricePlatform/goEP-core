package service

import (
	"context"

	sharedD "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (s *Service) SetPermissions(ctx context.Context, id string, permissionIDs []string) error {
	if _, err := s.RoleRepo.Find(ctx, id); err != nil {
		return sharedD.ManageError(err, "error loading role before permission assignment")
	}
	if err := s.RoleRepo.SetPermissions(ctx, id, permissionIDs); err != nil {
		return sharedD.ManageError(err, "error updating role permissions")
	}
	return nil
}
