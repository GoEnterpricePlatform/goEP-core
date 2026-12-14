package core

type GeneralSummary struct {
	TotalUsers      int `json:"total_users"`
	ActiveUsers     int `json:"active_users"`
	InactiveUsers   int `json:"inactive_users"`
	RoleCount       int `json:"role_count"`
	PermissionCount int `json:"permission_count"`
}

type UsersQuery struct {
	Query         string
	RoleID        string
	Status        string
	Page          int
	CurrentUserID string
}

type RoleOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type UserSummary struct {
	ID            string   `json:"id"`
	Email         string   `json:"email"`
	EmailVerified bool     `json:"email_verified"`
	Active        bool     `json:"active"`
	RoleIDs       []string `json:"role_ids"`
	Roles         []string `json:"roles"`
	CreatedAt     string   `json:"created_at"`
	IsCurrentUser bool     `json:"is_current_user"`
}

type UsersPage struct {
	Users      []UserSummary `json:"users"`
	Roles      []RoleOption  `json:"roles"`
	Total      int           `json:"total"`
	Page       int           `json:"page"`
	TotalPages int           `json:"total_pages"`
	Query      string        `json:"query"`
	RoleID     string        `json:"role_id"`
	Status     string        `json:"status"`
}
