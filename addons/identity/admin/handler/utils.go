package handler

import (
	"encoding/json"
	"net/http"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/claim"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/middlewares"
	sharedDomain "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func accessClaims(r *http.Request) (*claim.AccessTokenClaims, bool) {
	claims, ok := r.Context().Value(middlewares.AccessTokenClaimsIDKey).(*claim.AccessTokenClaims)
	return claims, ok && claims != nil
}

func hasPermission(claims *claim.AccessTokenClaims, required string) bool {
	for _, permission := range claims.Permissions {
		if permission == required {
			return true
		}
	}
	return false
}

func respondForbidden(w http.ResponseWriter) {
	sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeForbidden, "permission denied"))
}

func respondJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
