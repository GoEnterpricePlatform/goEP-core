package handler

import (
	"encoding/json"
	"net/http"

	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
	sharedDomain "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (h *Handler) SetUserActive(w http.ResponseWriter, r *http.Request) {
	claims, ok := accessClaims(r)
	if !ok || !hasPermission(claims, string(permissionDomain.PUserChangeActive)) {
		respondForbidden(w)
		return
	}
	userID := r.PathValue("userID")
	if userID == "" {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "missing user id"))
		return
	}
	if claims.UserID == userID {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "you cannot change your own account status"))
		return
	}
	var body struct {
		Active *bool `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Active == nil {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "active is required"))
		return
	}
	if err := h.UserSrv.SetActive(r.Context(), userID, *body.Active); err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]bool{"active": *body.Active})
}
