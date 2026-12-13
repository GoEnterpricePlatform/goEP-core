package handler

import (
	"encoding/json"
	"net/http"

	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
	sharedDomain "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (h *Handler) SetUserRoles(w http.ResponseWriter, r *http.Request) {
	claims, ok := accessClaims(r)
	if !ok || !hasPermission(claims, string(permissionDomain.PAdminManage)) {
		respondForbidden(w)
		return
	}
	userID := r.PathValue("userID")
	if userID == "" {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "missing user id"))
		return
	}
	if claims.UserID == userID {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "you cannot change your own roles"))
		return
	}
	var body struct {
		RoleIDs []string `json:"role_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.RoleIDs == nil {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "role_ids is required"))
		return
	}
	user, err := h.UserSrv.Get(r.Context(), userID)
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	if user == nil {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeNotFound, "user not found"))
		return
	}
	roles, err := h.RoleSrv.GetAll(r.Context())
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	validRoles := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		if role != nil {
			validRoles[role.ID] = struct{}{}
		}
	}
	roleIDs := make([]string, 0, len(body.RoleIDs))
	seen := make(map[string]struct{}, len(body.RoleIDs))
	for _, id := range body.RoleIDs {
		if _, ok := validRoles[id]; !ok {
			sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "invalid role"))
			return
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		roleIDs = append(roleIDs, id)
	}
	if err := h.UserSrv.SetRoles(r.Context(), userID, roleIDs); err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string][]string{"role_ids": roleIDs})
}
