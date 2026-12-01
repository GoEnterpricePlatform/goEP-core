package navigation

import sharedNavigation "github.com/GoEnterpricePlatform/goEP-core/internal/modules/navigation"

// AdminMenu contains the pages owned by the communication module.
// Sections and their child links can each point to their own page.
var AdminMenu = []sharedNavigation.Item{
	{
		Title:      "Overview",
		TitleKey:   "communication.nav.overview",
		Href:       "/v1/communication/",
		ActivePage: "overview",
	},
	{
		Title:      "Example group",
		TitleKey:   "communication.nav.example_group",
		Href:       "/v1/communication/example-group",
		ActivePage: "example-group",
		Children: []sharedNavigation.Item{
			{Title: "Example child", TitleKey: "communication.nav.example_child", Href: "/v1/communication/example", ActivePage: "example"},
		},
	},
}
