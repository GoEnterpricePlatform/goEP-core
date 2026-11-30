package handler

import (
	"net/http"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/claim"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
)

func (h *Handler) SetRolePermissions(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middlewares.AccessTokenClaimsTmplIDKey).(*claim.AccessTokenClaims)
	if !ok || claims == nil {
		http.Redirect(w, r, "/v1/goep-admin/auth/sign-in", http.StatusFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid permission assignment", http.StatusBadRequest)
		return
	}
	roleID := r.PathValue("roleID")
	if _, err := h.RoleSrv.Get(r.Context(), roleID); err != nil {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}
	permissions, err := h.PermissionSrv.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Unable to load permissions", http.StatusInternalServerError)
		return
	}
	validPermissions := make(map[string]struct{}, len(permissions))
	for _, permission := range permissions {
		if permission != nil {
			validPermissions[permission.ID] = struct{}{}
		}
	}
	permissionIDs := make([]string, 0, len(r.Form["permission_ids"]))
	seen := make(map[string]struct{}, len(r.Form["permission_ids"]))
	for _, permissionID := range r.Form["permission_ids"] {
		if _, ok := validPermissions[permissionID]; !ok {
			http.Error(w, "Invalid permission", http.StatusBadRequest)
			return
		}
		if _, ok := seen[permissionID]; ok {
			continue
		}
		seen[permissionID] = struct{}{}
		permissionIDs = append(permissionIDs, permissionID)
	}
	if err := h.RoleSrv.SetPermissions(r.Context(), roleID, permissionIDs); err != nil {
		http.Error(w, "Unable to update role permissions", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/v1/goep-admin/roles-permissions?saved=1", http.StatusSeeOther)
}
