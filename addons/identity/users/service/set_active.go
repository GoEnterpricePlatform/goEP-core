package service

import (
	"context"
	"time"

	sharedD "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (s *Service) SetActive(ctx context.Context, actorID, userID string, active bool) error {
	if userID == "" {
		return sharedD.NewAppError(sharedD.ErrCodeInvalidParams, "missing user id")
	}
	if actorID == userID {
		return sharedD.NewAppError(sharedD.ErrCodeInvalidParams, "you cannot change your own account status")
	}
	return s.UserRepo.UpdateActive(ctx, userID, active, time.Now().UTC())
}
