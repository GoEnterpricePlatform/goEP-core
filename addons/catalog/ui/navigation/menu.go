package navigation

import (
	moduleDomain "github.com/GoEnterpricePlatform/goEP-core/addons/catalog/domain"
	sharedNavigation "github.com/GoEnterpricePlatform/goEP-core/internal/modules/navigation"
)

// AdminMenu contains the dashboard sections owned by Catalog.
var AdminMenu = []sharedNavigation.Item{
	{
		Title:      "General",
		Href:       "/v1/catalog/",
		ActivePage: "general",
		Permission: moduleDomain.PCatalogViewGeneral,
	},
	{
		Title:      "Variations",
		Href:       "/v1/catalog/variations",
		ActivePage: "variations",
		Permission: moduleDomain.PCatalogViewVariations,
	},
	{
		Title:      "Paddle plans",
		Href:       "/v1/catalog/paddle-plans",
		ActivePage: "paddle-plans",
		Permission: moduleDomain.PCatalogViewPaddlePlans,
	},
	{
		Title:      "Polar plans",
		Href:       "/v1/catalog/polar-plans",
		ActivePage: "polar-plans",
		Permission: moduleDomain.PCatalogViewPolarPlans,
	},
}
