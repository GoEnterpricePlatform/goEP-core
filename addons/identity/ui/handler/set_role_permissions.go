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
	if _, err := h.RoleSrv.SetPermissions(r.Context(), roleID, r.Form["permission_ids"]); err != nil {
		http.Error(w, "Unable to update role permissions", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/v1/goep-admin/roles-permissions?saved=1", http.StatusSeeOther)
}
