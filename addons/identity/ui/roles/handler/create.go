package handler

import (
	"context"
	"net/http"

	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/core"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/ui/components"
	sharedC "github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/core"
	"github.com/starfederation/datastar-go/datastar"
)

func (h Handler) Create(w http.ResponseWriter, r *http.Request) {

	// It is used to test the state of charge
	// time.Sleep(3 * time.Second)

	// It serves to validate that the error is displayed correctly in the UI
	/* if true {
		sse := datastar.NewSSE(w, r)

		_ = sse.MarshalAndPatchSignals(map[string]any{
			"error":      translateRoleError(r.Context(), "Invalid request"),
			"is_loading": false,
		})
		return
	} */

	var signals struct {
		RoleForm struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"role_form"`
	}

	if err := datastar.ReadSignals(r, &signals); err != nil {
		sse := datastar.NewSSE(w, r)

		_ = sse.MarshalAndPatchSignals(map[string]any{
			"error":      translateRoleError(r.Context(), "Invalid request"),
			"is_loading": false,
		})

		return
	}

	req := &core.CreateRoleReq{
		Name: signals.RoleForm.Name,
	}

	err := req.Validate()
	if err != nil {
		sse := datastar.NewSSE(w, r)
		_ = sse.MarshalAndPatchSignals(map[string]any{
			"error":      translateRoleError(r.Context(), sharedC.UiErrorResp(err)),
			"is_loading": false,
		})
		return
	}

	role := &domain.Role{Name: req.Name}

	err = h.RoleSrv.Create(context.Background(), role)
	if err != nil {
		sse := datastar.NewSSE(w, r)
		_ = sse.MarshalAndPatchSignals(map[string]any{
			"error":      translateRoleError(r.Context(), sharedC.UiErrorResp(err)),
			"is_loading": false,
		})
		return
	}

	sse := datastar.NewSSE(w, r)

	_ = sse.MarshalAndPatchSignals(map[string]any{
		"error":      "",
		"is_loading": false,

		"modal": map[string]any{
			"domain": "",
			"action": "",
		},

		"role_form": map[string]any{
			"id":   "",
			"name": "",
		},
	})

	if err := sse.PatchElementTempl(
		components.RoleRow(
			role,
			h.hasPermission(r, string(permissionDomain.PRoleUpdate)),
			h.hasPermission(r, string(permissionDomain.PRoleDelete)),
			h.hasPermission(r, string(permissionDomain.PRoleAssignPermissions)),
		),
		datastar.WithSelector("#role-list-body"),
		datastar.WithModeAppend(),
	); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !h.hasPermission(r, string(permissionDomain.PRoleAssignPermissions)) {
		return
	}
	permissions, err := h.PermissionSrv.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Unable to load permissions", http.StatusInternalServerError)
		return
	}
	if err := sse.PatchElementTempl(
		components.RolePermissionAssignmentDialog(role, components.GroupPermissions(permissions)),
		datastar.WithSelector("#role-permission-dialogs"),
		datastar.WithModeAppend(),
	); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
