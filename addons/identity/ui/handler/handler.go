package handler

import (
	"net/http"

	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	permissionPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	rolePort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/port"
	rolesHandler "github.com/GoEnterpricePlatform/goEP-core/addons/identity/ui/roles/handler"
	userPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
	sharedNavigation "github.com/GoEnterpricePlatform/goEP-core/internal/modules/navigation"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
	"github.com/a-h/templ"
)

// DashboardLayout lets the web application wrap module content in its shared dashboard shell.
type DashboardLayout func(activePage string, roles, permissions []string, menu []sharedNavigation.Item, content templ.Component) templ.Component

type Handler struct {
	UserSrv         userPort.UserSrv
	RoleSrv         rolePort.RoleSrv
	PermissionSrv   permissionPort.PermissionSrv
	MdwSrvTmpl      *middlewares.MdwSrvTmpl
	DashboardLayout DashboardLayout
	Roles           *rolesHandler.Handler
}

func NewHandler(
	userSrv userPort.UserSrv,
	roleSrv rolePort.RoleSrv,
	permissionSrv permissionPort.PermissionSrv,
	apiBaseURL string,
	mdwSrvTmpl *middlewares.MdwSrvTmpl,
	dashboardLayout DashboardLayout,
) *Handler {
	return &Handler{
		UserSrv:         userSrv,
		RoleSrv:         roleSrv,
		PermissionSrv:   permissionSrv,
		MdwSrvTmpl:      mdwSrvTmpl,
		DashboardLayout: dashboardLayout,
		Roles:           rolesHandler.NewRolesTmplHandler(roleSrv, permissionSrv, apiBaseURL, mdwSrvTmpl),
	}
}

// RegisterRoutes attaches Identity's dashboard pages and role actions to the web template mux.
func (h *Handler) RegisterRoutes(templateV1 *http.ServeMux) {
	templateV1.Handle("/goep-admin/general", h.MdwSrvTmpl.Authenticate(
		h.MdwSrvTmpl.RequirePermission(string(permissionDomain.PIdentityViewGeneral), http.HandlerFunc(h.GeneralPage)),
	))
	templateV1.Handle("/goep-admin/users", h.MdwSrvTmpl.Authenticate(
		h.MdwSrvTmpl.RequirePermission(string(permissionDomain.PIdentityViewUsers), http.HandlerFunc(h.UsersPage)),
	))
	templateV1.Handle("POST /goep-admin/users/{userID}/status", h.MdwSrvTmpl.Authenticate(
		h.MdwSrvTmpl.RequirePermission(string(permissionDomain.PUserChangeActive), http.HandlerFunc(h.SetUserActive)),
	))
	templateV1.Handle("POST /goep-admin/users/{userID}/roles", h.MdwSrvTmpl.Authenticate(
		h.MdwSrvTmpl.RequirePermission(string(permissionDomain.PUserAssignRoles), http.HandlerFunc(h.SetUserRoles)),
	))
	templateV1.Handle("POST /goep-admin/roles/{roleID}/permissions", h.MdwSrvTmpl.Authenticate(
		h.MdwSrvTmpl.RequirePermission(string(permissionDomain.PRoleAssignPermissions), http.HandlerFunc(h.SetRolePermissions)),
	))
	templateV1.Handle("/goep-admin/roles-permissions", h.MdwSrvTmpl.Authenticate(
		h.MdwSrvTmpl.RequirePermission(string(permissionDomain.PIdentityViewRolesPermissions), http.HandlerFunc(h.RolesPermissionsPage)),
	))
	templateV1.Handle("/goep-admin/settings", h.MdwSrvTmpl.Authenticate(
		h.MdwSrvTmpl.RequirePermission(string(permissionDomain.PIdentityViewSettings), http.HandlerFunc(h.SettingsPage)),
	))

	h.Roles.RegisterRoutes(nil, templateV1)
}
