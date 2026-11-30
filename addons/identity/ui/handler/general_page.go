package handler

import (
	"net/http"

	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/claim"
	identityPages "github.com/GoEnterpricePlatform/goEP-core/addons/identity/ui/pages"
	userPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
)

func (h *Handler) GeneralPage(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(
		middlewares.AccessTokenClaimsTmplIDKey,
	).(*claim.AccessTokenClaims)

	if !ok || claims == nil {
		http.Redirect(
			w,
			r,
			"/v1/goep-admin/auth/sign-in",
			http.StatusFound,
		)
		return
	}

	_, totalUsers, err := h.UserSrv.List(r.Context(), userPort.UserFilter{Limit: 1})
	if err != nil {
		http.Error(w, "Unable to load user summary", http.StatusInternalServerError)
		return
	}
	active := true
	_, activeUsers, err := h.UserSrv.List(r.Context(), userPort.UserFilter{Active: &active, Limit: 1})
	if err != nil {
		http.Error(w, "Unable to load user summary", http.StatusInternalServerError)
		return
	}
	roles, err := h.RoleSrv.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Unable to load role summary", http.StatusInternalServerError)
		return
	}
	permissions, err := h.PermissionSrv.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Unable to load permission summary", http.StatusInternalServerError)
		return
	}
	canViewUsers := claimsHasPermission(claims.Permissions, string(permissionDomain.PIdentityViewUsers))
	canViewRoles := claimsHasPermission(claims.Permissions, string(permissionDomain.PIdentityViewRolesPermissions))
	canViewSettings := claimsHasPermission(claims.Permissions, string(permissionDomain.PIdentityViewSettings))
	h.renderDashboard(w, r, claims, "general", identityPages.GeneralContent(
		totalUsers,
		activeUsers,
		len(roles),
		len(permissions),
		canViewUsers,
		canViewRoles,
		canViewSettings,
	))
}
