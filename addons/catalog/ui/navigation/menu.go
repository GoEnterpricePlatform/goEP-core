package navigation

import (
	moduleDomain "github.com/GoEnterpricePlatform/goEP-core/addons/catalog/domain"
	sharedNavigation "github.com/GoEnterpricePlatform/goEP-core/internal/modules/navigation"
)

// AdminMenu contains the dashboard sections owned by Catalog.
var AdminMenu = []sharedNavigation.Item{
	{
		Title:      "General",
		TitleKey:   "catalog.nav.general",
		Href:       "/v1/catalog/",
		ActivePage: "general",
		Permission: moduleDomain.PCatalogViewGeneral,
	},
	{
		Title:      "Variations",
		TitleKey:   "catalog.nav.variations",
		Href:       "/v1/catalog/variations",
		ActivePage: "variations",
		Permission: moduleDomain.PCatalogViewVariations,
	},
	{
		Title:      "Paddle plans",
		TitleKey:   "catalog.nav.paddle_plans",
		Href:       "/v1/catalog/paddle-plans",
		ActivePage: "paddle-plans",
		Permission: moduleDomain.PCatalogViewPaddlePlans,
	},
	{
		Title:      "Polar plans",
		TitleKey:   "catalog.nav.polar_plans",
		Href:       "/v1/catalog/polar-plans",
		ActivePage: "polar-plans",
		Permission: moduleDomain.PCatalogViewPolarPlans,
	},
}
