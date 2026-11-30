package service

import (
	"context"

	sharedD "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (s *Service) SignOut(ctx context.Context, refreshTokenID string) error {
	if err := s.SessionSrv.DeleteByRTokenID(ctx, refreshTokenID); err != nil {
		return sharedD.ManageError(err, "failed to sign out")
	}
	return nil
}
