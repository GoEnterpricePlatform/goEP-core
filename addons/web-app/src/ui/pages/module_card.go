package pages

import "strings"

// ModuleCard is the presentation metadata shown in the admin module catalog.
type ModuleCard struct {
	Name    string
	Version string
	Summary string
	IconURL string
	Href    string
}

func userInitial(email string) string {
	for _, r := range strings.TrimSpace(email) {
		return strings.ToUpper(string(r))
	}
	return "?"
}
