package service

import (
	"context"
	"time"

	sharedD "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (s *Service) SetRoles(ctx context.Context, actorID, userID string, roleIDs []string) ([]string, error) {
	if userID == "" {
		return nil, sharedD.NewAppError(sharedD.ErrCodeInvalidParams, "missing user id")
	}
	if actorID == userID {
		return nil, sharedD.NewAppError(sharedD.ErrCodeInvalidParams, "you cannot change your own roles")
	}
	user, err := s.UserRepo.Find(ctx, userID)
	if err != nil {
		return nil, sharedD.ManageError(err, "error loading user before role assignment")
	}
	if user == nil {
		return nil, sharedD.NewAppError(sharedD.ErrCodeNotFound, "user not found")
	}
	uniqueIDs := make([]string, 0, len(roleIDs))
	seen := make(map[string]struct{}, len(roleIDs))
	for _, roleID := range roleIDs {
		if _, exists := seen[roleID]; exists {
			continue
		}
		seen[roleID] = struct{}{}
		uniqueIDs = append(uniqueIDs, roleID)
	}
	roles, err := s.RoleRepo.FindByIDs(ctx, uniqueIDs)
	if err != nil {
		return nil, sharedD.ManageError(err, "error validating assigned roles")
	}
	if len(roles) != len(uniqueIDs) {
		return nil, sharedD.NewAppError(sharedD.ErrCodeInvalidParams, "invalid role")
	}
	if err := s.UserRepo.UpdateRoles(ctx, userID, uniqueIDs, time.Now().UTC()); err != nil {
		return nil, sharedD.ManageError(err, "error updating user roles")
	}
	return uniqueIDs, nil
}
