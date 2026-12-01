package handler

import (
	"context"

	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/i18n"
)

var roleErrorMessages = map[string]string{
	"Invalid request":                   "identity.errors.invalid_request",
	"Role ID is required":               "identity.errors.role_id_required",
	"name is required":                  "identity.errors.name_required",
	"name cannot exceed 100 characters": "identity.errors.name_too_long",
}

func translateRoleError(ctx context.Context, message string) string {
	if messageID, ok := roleErrorMessages[message]; ok {
		return i18n.T(ctx, messageID)
	}
	return message
}
