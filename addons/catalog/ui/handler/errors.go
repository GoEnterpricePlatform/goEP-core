package handler

import (
	"context"

	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/i18n"
)

var catalogErrorMessages = map[string]string{
	"Invalid request":                       "catalog.errors.invalid_request",
	"Variation ID is required":              "catalog.errors.variation_id_required",
	"Variation and option IDs are required": "catalog.errors.variation_option_ids_required",
	"Plan ID is required":                   "catalog.errors.plan_id_required",
	"Plan item is required":                 "catalog.errors.plan_item_required",
	"Feature is required":                   "catalog.errors.feature_required",
	"Name, Paddle Product ID and at least one item are required": "catalog.errors.plan_fields_required",
	"Every combination needs a Paddle Price ID":                  "catalog.errors.price_id_required",
	"Add at least one feature to every combination":              "catalog.errors.feature_required_for_combination",
	"label is required":                            "catalog.errors.label_required",
	"value is required":                            "catalog.errors.value_required",
	"name is required":                             "catalog.errors.name_required",
	"name cannot exceed 100 characters":            "catalog.errors.name_too_long",
	"order cannot be negative":                     "catalog.errors.order_negative",
	"description cannot be blank":                  "catalog.errors.description_blank",
	"paddle product id is required for plan":       "catalog.errors.product_id_required",
	"at least one plan item is required":           "catalog.errors.plan_item_required",
	"variant options are required for plan items":  "catalog.errors.variant_options_required",
	"single plan must not contain variant options": "catalog.errors.single_plan_variants",
}

func translateCatalogError(ctx context.Context, message string) string {
	if messageID, ok := catalogErrorMessages[message]; ok {
		return i18n.T(ctx, messageID)
	}
	return message
}
