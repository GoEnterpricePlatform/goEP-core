package handler

import (
	"encoding/json"
	"net/http"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
	sharedDomain "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (h *Handler) SetUserActive(w http.ResponseWriter, r *http.Request) {
	claims, ok := identityCore.RequirePermission(w, r, string(permissionDomain.PUserChangeActive))
	if !ok {
		return
	}
	var body identityCore.SetUserActiveRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Active == nil {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "active is required"))
		return
	}
	if err := h.UserSrv.SetActive(r.Context(), claims.UserID, r.PathValue("userID"), *body.Active); err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	identityCore.RespondJSON(w, http.StatusOK, identityCore.SetUserActiveResponse{Active: *body.Active})
}
