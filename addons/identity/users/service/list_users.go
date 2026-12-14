package service

import (
	"context"
	"strings"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	userPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
)

const usersPageSize = 10

func (s *Service) ListUsers(ctx context.Context, query identityCore.UsersQuery) (*identityCore.UsersPage, error) {
	query.Query = strings.TrimSpace(query.Query)
	if query.Page < 1 || query.Page > 1_000_000 {
		query.Page = 1
	}
	const pageSize = usersPageSize

	roles, err := s.RoleRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	roleNames := make(map[string]string, len(roles))
	roleOptions := make([]identityCore.RoleOption, 0, len(roles))
	validRole := query.RoleID == ""
	for _, role := range roles {
		if role == nil {
			continue
		}
		roleNames[role.ID] = role.Name
		roleOptions = append(roleOptions, identityCore.RoleOption{ID: role.ID, Name: role.Name})
		if role.ID == query.RoleID {
			validRole = true
		}
	}
	if !validRole {
		query.RoleID = ""
	}

	var active *bool
	switch query.Status {
	case "active":
		value := true
		active = &value
	case "inactive":
		value := false
		active = &value
	default:
		query.Status = ""
	}
	filter := userPort.UserFilter{Query: query.Query, RoleID: query.RoleID, Active: active, Limit: pageSize}
	filter.Offset = (query.Page - 1) * pageSize
	users, total, err := s.UserRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if query.Page > totalPages {
		query.Page = totalPages
		filter.Offset = (query.Page - 1) * pageSize
		users, total, err = s.UserRepo.List(ctx, filter)
		if err != nil {
			return nil, err
		}
		totalPages = (total + pageSize - 1) / pageSize
		if totalPages < 1 {
			totalPages = 1
		}
	}

	items := make([]identityCore.UserSummary, 0, len(users))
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
		items = append(items, identityCore.UserSummary{
			ID: user.ID, Email: user.Email, EmailVerified: user.EmailVerified,
			Active: user.IsActive, RoleIDs: append([]string{}, user.RoleIDs...), Roles: userRoles,
			CreatedAt: createdAt, IsCurrentUser: user.ID == query.CurrentUserID,
		})
	}
	return &identityCore.UsersPage{
		Users: items, Roles: roleOptions, Total: total, Page: query.Page, TotalPages: totalPages,
		Query: query.Query, RoleID: query.RoleID, Status: query.Status,
	}, nil
}
