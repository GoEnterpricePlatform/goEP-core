package handler

import (
	"net/http"
	"strconv"
	"strings"

	userPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
)


const pageSize = 10

type roleSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type userSummary struct {
	ID            string   `json:"id"`
	Email         string   `json:"email"`
	EmailVerified bool     `json:"email_verified"`
	Active        bool     `json:"active"`
	RoleIDs       []string `json:"role_ids"`
	Roles         []string `json:"roles"`
	CreatedAt     string   `json:"created_at"`
	IsCurrentUser bool     `json:"is_current_user"`
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	claims, ok := accessClaims(r)
	if !ok || !hasPermission(claims, string(permissionDomain.PIdentityViewUsers)) {
		respondForbidden(w)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	roleID := r.URL.Query().Get("role")
	status := r.URL.Query().Get("status")
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 || page > 1_000_000 {
		page = 1
	}

	var active *bool
	switch status {
	case "active":
		value := true
		active = &value
	case "inactive":
		value := false
		active = &value
	default:
		status = ""
	}

	roles, err := h.RoleSrv.GetAll(r.Context())
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	validRole := roleID == ""
	roleNames := make(map[string]string, len(roles))
	roleOptions := make([]roleSummary, 0, len(roles))
	for _, role := range roles {
		if role == nil {
			continue
		}
		roleNames[role.ID] = role.Name
		roleOptions = append(roleOptions, roleSummary{ID: role.ID, Name: role.Name})
		if role.ID == roleID {
			validRole = true
		}
	}
	if !validRole {
		roleID = ""
	}

	users, total, err := h.UserSrv.List(r.Context(), userPort.UserFilter{
		Query: query, RoleID: roleID, Active: active, Limit: pageSize, Offset: (page - 1) * pageSize,
	})
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
		users, total, err = h.UserSrv.List(r.Context(), userPort.UserFilter{
			Query: query, RoleID: roleID, Active: active, Limit: pageSize, Offset: (page - 1) * pageSize,
		})
		if err != nil {
			sharedCore.RespondError(w, err)
			return
		}
	}

	items := make([]userSummary, 0, len(users))
	for _, user := range users {
		if user == nil {
			continue
		}
		userRoles := make([]string, 0, len(user.RoleIDs))
		for _, id := range user.RoleIDs {
			if name := roleNames[id]; name != "" {
				userRoles = append(userRoles, name)
			}
		}
		createdAt := ""
		if user.CreatedAt != nil {
			createdAt = user.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
		}
		items = append(items, userSummary{
			ID: user.ID, Email: user.Email, EmailVerified: user.EmailVerified,
			Active: user.IsActive, RoleIDs: append([]string{}, user.RoleIDs...), Roles: userRoles,
			CreatedAt: createdAt, IsCurrentUser: user.ID == claims.UserID,
		})
	}

	canManageRoles := hasPermission(claims, string(permissionDomain.PAdminManage))
	respondJSON(w, http.StatusOK, map[string]any{
		"users":             items,
		"roles":             roleOptions,
		"total":             total,
		"page":              page,
		"total_pages":       totalPages,
		"query":             query,
		"role_id":           roleID,
		"status":            status,
		"can_change_active": hasPermission(claims, string(permissionDomain.PUserChangeActive)),
		"can_manage_roles":  canManageRoles,
	})
}