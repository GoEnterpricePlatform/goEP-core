package handler

import (
	"net/http"

	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/claim"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/ui/components"
	identityPages "github.com/GoEnterpricePlatform/goEP-core/addons/identity/ui/pages"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
	sharedC "github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/core"
	"github.com/starfederation/datastar-go/datastar"
)

func (h *Handler) RolesPermissionsPage(w http.ResponseWriter, r *http.Request) {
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

	roles, err := h.RoleSrv.GetAll(r.Context())
	if err != nil {
		sse := datastar.NewSSE(w, r)
		sse.MarshalAndPatchSignals(map[string]any{
			"error": sharedC.UiErrorResp(err),
		})
		return
	}

	permissions, err := h.PermissionSrv.GetAll(r.Context())
	if err != nil {
		sse := datastar.NewSSE(w, r)
		sse.MarshalAndPatchSignals(map[string]any{"error": sharedC.UiErrorResp(err)})
		return
	}
	groups := components.GroupPermissions(permissions)
	saved := r.URL.Query().Get("saved") == "1"
	h.renderDashboard(w, r, claims, "roles-permissions", identityPages.RolesPermissionsContent(
		roles, groups, saved,
		claimsHasPermission(claims.Permissions, string(permissionDomain.PRoleCreate)),
		claimsHasPermission(claims.Permissions, string(permissionDomain.PRoleUpdate)),
		claimsHasPermission(claims.Permissions, string(permissionDomain.PRoleDelete)),
		claimsHasPermission(claims.Permissions, string(permissionDomain.PRoleAssignPermissions)),
	))
}
