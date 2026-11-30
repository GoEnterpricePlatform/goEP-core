package pages

type UserItem struct {
	ID            string
	Email         string
	RoleIDs       []string
	Roles         []string
	Active        bool
	CreatedAt     string
	CanToggle     bool
	IsCurrentUser bool
}

func (u UserItem) HasRole(roleID string) bool {
	for _, currentRoleID := range u.RoleIDs {
		if currentRoleID == roleID {
			return true
		}
	}
	return false
}
