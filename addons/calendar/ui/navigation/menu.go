package navigation

import sharedNavigation "github.com/GoEnterpricePlatform/goEP-core/internal/modules/navigation"

// AdminMenu contains the pages owned by the calendar module.
// Sections and their child links can each point to their own page.
var AdminMenu = []sharedNavigation.Item{
	{
		Title:      "Calendario",
		TitleKey:   "calendar.title",
		Href:       "/v1/calendar/",
		ActivePage: "overview",
	},
}
