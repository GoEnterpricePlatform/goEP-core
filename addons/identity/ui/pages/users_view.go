package pages

type UserItem struct {
	ID            string
	Email         string
	Roles         []string
	Active        bool
	CreatedAt     string
	CanToggle     bool
	IsCurrentUser bool
}
