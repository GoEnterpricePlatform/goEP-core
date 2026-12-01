package pages

import (
	"context"
	"strings"

	sharedi18n "github.com/GoEnterpricePlatform/goEP-core/internal/shared/i18n"
)

// ModuleCard is the presentation metadata shown in the admin module catalog.
type ModuleCard struct {
	Name    string
	Version string
	Summary string
	IconURL string
	Href    string
}

func moduleName(ctx context.Context, module ModuleCard) string {
	return moduleMetadata(ctx, module, "name", module.Name)
}

func moduleSummary(ctx context.Context, module ModuleCard) string {
	return moduleMetadata(ctx, module, "summary", module.Summary)
}

func moduleMetadata(ctx context.Context, module ModuleCard, field, fallback string) string {
	key := "module." + module.Name + "." + field
	translated := sharedi18n.T(ctx, key)
	if translated == key {
		return fallback
	}
	return translated
}

func userInitial(email string) string {
	for _, r := range strings.TrimSpace(email) {
		return strings.ToUpper(string(r))
	}
	return "?"
}
