package utils

import (
	"github.com/Hyperscal-Solutions/ppms-golang/api/models"
	"github.com/Hyperscal-Solutions/ppms-golang/api/models/response"
)

// MapToResponse takes a slice of models and a mapper function, and returns a slice of response structs
func MapToResponseList[T any, U any](models []T, mapper func(T) U) []U {
	var responses = make([]U, 0)
	for _, model := range models {
		responses = append(responses, mapper(model))
	}
	return responses
}

func MapToSingleResponse[T any, U any](model T, mapper func(T) U) U {
	return mapper(model)
}

func MapAddonToResponse(addon *models.Addon) response.AddonResponse {
	return response.AddonResponse{
		ID:                    addon.ID,
		ItemCode:              addon.ItemCode,
		Description:           addon.Description,
		OutrightPrice:         addon.OutrightPrice,
		StaggeredPrice:        addon.StaggeredPrice,
		DownpaymentPrice:      addon.DownpaymentPrice,
		DownpaymentStaggered:  addon.DownpaymentStaggered,
		DownpaymentPercentage: addon.DownpaymentPercentage,
		DeliveryFee:           addon.DeliveryFee,
		SetupFee:              addon.SetupFee,
		ProductCategory:       addon.ProductCategory,
	}
}

func MapAddonCategoryToResponse(addonCategory models.AddonCategory) response.AddonCategoryResponse {
	return response.AddonCategoryResponse{
		ID:   addonCategory.ID,
		Name: addonCategory.Name,
	}
}
