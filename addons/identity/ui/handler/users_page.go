package handler

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/claim"
	identityPages "github.com/GoEnterpricePlatform/goEP-core/addons/identity/ui/pages"
	userDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
)

func (h *Handler) UsersPage(w http.ResponseWriter, r *http.Request) {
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

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	roleID := r.URL.Query().Get("role")
	status := r.URL.Query().Get("status")
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	if page > 1_000_000 {
		page = 1
	}
	var active *bool
	if status == "active" {
		value := true
		active = &value
	} else if status == "inactive" {
		value := false
		active = &value
	} else {
		status = ""
	}

	roles, err := h.RoleSrv.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Unable to load roles", http.StatusInternalServerError)
		return
	}
	validRole := roleID == ""
	for _, role := range roles {
		if role.ID == roleID {
			validRole = true
			break
		}
	}
	if !validRole {
		roleID = ""
	}
	const pageSize = 10
	users, total, err := h.UserSrv.List(r.Context(), port.UserFilter{
		Query: query, RoleID: roleID, Active: active, Limit: pageSize, Offset: (page - 1) * pageSize,
	})
	if err != nil {
		http.Error(w, "Unable to load users", http.StatusInternalServerError)
		return
	}
	roleNames := make(map[string]string, len(roles))
	for _, role := range roles {
		roleNames[role.ID] = role.Name
	}
	canToggle := claimsHasPermission(claims.Permissions, string(permissionDomain.PUserChangeActive))
	items := makeUserItems(users, roleNames, canToggle, claims.UserID)
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
		users, total, err = h.UserSrv.List(r.Context(), port.UserFilter{
			Query: query, RoleID: roleID, Active: active, Limit: pageSize, Offset: (page - 1) * pageSize,
		})
		if err != nil {
			http.Error(w, "Unable to load users", http.StatusInternalServerError)
			return
		}
		items = makeUserItems(users, roleNames, canToggle, claims.UserID)
	}
	pageURL := func(target int) string {
		values := url.Values{}
		if query != "" {
			values.Set("q", query)
		}
		if roleID != "" {
			values.Set("role", roleID)
		}
		if status != "" {
			values.Set("status", status)
		}
		values.Set("page", strconv.Itoa(target))
		return "/v1/goep-admin/users?" + values.Encode()
	}
	canAssignRoles := claimsHasPermission(claims.Permissions, string(permissionDomain.PUserAssignRoles))
	saved := r.URL.Query().Get("saved") == "1"
	h.renderDashboard(w, r, claims, "users", identityPages.UsersContent(items, roles, query, roleID, status, page, totalPages, total, pageURL(page-1), pageURL(page+1), canAssignRoles, saved))
}

func makeUserItems(users []*userDomain.User, roleNames map[string]string, canToggle bool, currentUserID string) []identityPages.UserItem {
	items := make([]identityPages.UserItem, 0, len(users))
	for _, user := range users {
		userRoles := make([]string, 0, len(user.RoleIDs))
		for _, id := range user.RoleIDs {
			if name := roleNames[id]; name != "" {
				userRoles = append(userRoles, name)
			}
		}
		createdAt := "—"
		if user.CreatedAt != nil {
			createdAt = user.CreatedAt.Format("2006-01-02")
		}
		items = append(items, identityPages.UserItem{
			ID: user.ID, Email: user.Email, RoleIDs: append([]string{}, user.RoleIDs...), Roles: userRoles, Active: user.IsActive,
			CreatedAt: createdAt, CanToggle: canToggle && user.ID != currentUserID,
			IsCurrentUser: user.ID == currentUserID,
		})
	}
	return items
}

func claimsHasPermission(permissions []string, required string) bool {
	for _, permission := range permissions {
		if permission == required {
			return true
		}
	}
	return false
}

func (h *Handler) SetUserActive(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middlewares.AccessTokenClaimsTmplIDKey).(*claim.AccessTokenClaims)
	if !ok || claims == nil {
		http.Redirect(w, r, "/v1/goep-admin/auth/sign-in", http.StatusFound)
		return
	}
	active, err := strconv.ParseBool(r.FormValue("active"))
	if err != nil {
		http.Error(w, "Invalid user status", http.StatusBadRequest)
		return
	}
	if err := h.UserSrv.SetActive(r.Context(), claims.UserID, r.PathValue("userID"), active); err != nil {
		http.Error(w, "Unable to update user status", http.StatusInternalServerError)
		return
	}
	query := r.URL.Query()
	for _, key := range []string{"q", "role", "status", "page"} {
		if value := r.FormValue(key); value != "" {
			query.Set(key, value)
		}
	}
	http.Redirect(w, r, "/v1/goep-admin/users?"+query.Encode(), http.StatusSeeOther)
}

func (h *Handler) SetUserRoles(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middlewares.AccessTokenClaimsTmplIDKey).(*claim.AccessTokenClaims)
	if !ok || claims == nil {
		http.Redirect(w, r, "/v1/goep-admin/auth/sign-in", http.StatusFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid role assignment", http.StatusBadRequest)
		return
	}
	userID := r.PathValue("userID")
	if _, err := h.UserSrv.SetRoles(r.Context(), claims.UserID, userID, r.Form["role_ids"]); err != nil {
		http.Error(w, "Unable to update user roles", http.StatusInternalServerError)
		return
	}
	query := url.Values{"saved": {"1"}}
	for _, key := range []string{"q", "role", "status", "page"} {
		if value := strings.TrimSpace(r.FormValue(key)); value != "" {
			query.Set(key, value)
		}
	}
	http.Redirect(w, r, "/v1/goep-admin/users?"+query.Encode(), http.StatusSeeOther)
}
