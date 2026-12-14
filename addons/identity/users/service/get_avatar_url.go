package service

import (
	"context"

	sharedD "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (s *Service) GetAvatarURL(ctx context.Context, userID string) (string, error) {
	user, err := s.UserRepo.Find(ctx, userID)
	if err != nil {
		return "", sharedD.ManageError(err, "")
	}
	if user.ImgPath == nil || *user.ImgPath == "" {
		return "", nil
	}

	avatarURL, err := s.UserFileStg.GetImage(ctx, *user.ImgPath)
	if err != nil {
		return "", sharedD.ManageError(err, "")
	}
	return avatarURL, nil
}
