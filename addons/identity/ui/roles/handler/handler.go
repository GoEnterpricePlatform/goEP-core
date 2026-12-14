package handler

import (
	"net/http"

	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	permissionP "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	roleP "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/port"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/claim"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
)

type Handler struct {
	RoleSrv       roleP.RoleSrv
	PermissionSrv permissionP.PermissionSrv
	ApiBaseUrl    string
	MdwSrvTmpl    *middlewares.MdwSrvTmpl
}

func (h *Handler) hasPermission(r *http.Request, permission string) bool {
	claims, ok := r.Context().Value(middlewares.AccessTokenClaimsTmplIDKey).(*claim.AccessTokenClaims)
	if !ok || claims == nil {
		return false
	}
	for _, assigned := range claims.Permissions {
		if assigned == permission {
			return true
		}
	}
	return false
}

func NewRolesTmplHandler(
	roleSrv roleP.RoleSrv,
	permissionSrv permissionP.PermissionSrv,
	apiBaseUrl string,
	mdwSrvtmpl *middlewares.MdwSrvTmpl,
) *Handler {
	h := &Handler{
		RoleSrv:       roleSrv,
		PermissionSrv: permissionSrv,
		ApiBaseUrl:    apiBaseUrl,
		MdwSrvTmpl:    mdwSrvtmpl,
	}

	return h
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux, templateV1 *http.ServeMux) {

	// Protect routes with middlewares
	// Actions - form submissions
	templateV1.Handle("POST /roles", h.MdwSrvTmpl.Authenticate(h.MdwSrvTmpl.RequirePermission(string(permissionDomain.PRoleCreate), http.HandlerFunc(h.Create))))
	//templateV1.HandleFunc("GET /roles/{id}", h.Get)
	//templateV1.HandleFunc("GET /roles", h.GetAll)
	templateV1.Handle("PUT /roles/{id}", h.MdwSrvTmpl.Authenticate(h.MdwSrvTmpl.RequirePermission(string(permissionDomain.PRoleUpdate), http.HandlerFunc(h.Update))))
	templateV1.Handle("DELETE /roles/{id}", h.MdwSrvTmpl.Authenticate(h.MdwSrvTmpl.RequirePermission(string(permissionDomain.PRoleDelete), http.HandlerFunc(h.Delete))))

}
