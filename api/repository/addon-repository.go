package repository

import (
	"github.com/Hyperscal-Solutions/ppms-golang/api/config"
	"github.com/Hyperscal-Solutions/ppms-golang/api/models"
	"github.com/Hyperscal-Solutions/ppms-golang/api/models/request"
	"github.com/Hyperscal-Solutions/ppms-golang/api/models/response"
	"github.com/Hyperscal-Solutions/ppms-golang/api/utils"
	"github.com/jinzhu/gorm"
)

// Addon

type AddonRepository interface {
	GetListAddons(pagination models.Pagination) (*models.Pagination, error)
	GetAddon(id int64) response.AddonResponse
	CreateAddon(data request.AddonRequest) response.AddonResponse
	UpdateAddon(id int64, updateAddon *request.AddonRequest) response.AddonResponse
	DeleteAddon(id int64) models.Addon
}

type addonRepository struct {
	db *gorm.DB
}

func NewAddonRepository() AddonRepository {
	return &addonRepository{db: config.GetDB()}
}

func (r *addonRepository) GetListAddons(pagination models.Pagination) (*models.Pagination, error) {
	var Addons []*models.Addon

	r.db.Scopes(models.Paginate(Addons, &pagination, r.db)).Find(&Addons)
	pagination.Rows = utils.MapToResponseList(Addons, utils.MapAddonToResponse)

	return &pagination, nil
}

func (r *addonRepository) GetAddon(id int64) response.AddonResponse {
	var getAddon *models.Addon
	r.db.Where("ID=?", id).Find(&getAddon)
	return utils.MapToSingleResponse(getAddon, utils.MapAddonToResponse)
}

func (r *addonRepository) CreateAddon(data request.AddonRequest) response.AddonResponse {
	addon := models.Addon{
		ItemCode:              data.ItemCode,
		Description:           data.Description,
		OutrightPrice:         data.OutrightPrice,
		StaggeredPrice:        data.StaggeredPrice,
		DownpaymentPrice:      data.DownpaymentPrice,
		DownpaymentStaggered:  data.DownpaymentStaggered,
		DownpaymentPercentage: data.DownpaymentPercentage,
		DeliveryFee:           data.DeliveryFee,
		SetupFee:              data.SetupFee,
		ProductCategory:       data.ProductCategory,
	}

	r.db.Create(&addon)
	return r.GetAddon(int64(addon.ID))
}

func (r *addonRepository) UpdateAddon(id int64, data *request.AddonRequest) response.AddonResponse {
	var addonDetails models.Addon
	r.db.Where("ID=?", id).Find(&addonDetails)
	addon := models.Addon{
		ItemCode:              data.ItemCode,
		Description:           data.Description,
		OutrightPrice:         data.OutrightPrice,
		StaggeredPrice:        data.StaggeredPrice,
		DownpaymentPrice:      data.DownpaymentPrice,
		DownpaymentStaggered:  data.DownpaymentStaggered,
		DownpaymentPercentage: data.DownpaymentPercentage,
		DeliveryFee:           data.DeliveryFee,
		SetupFee:              data.SetupFee,
		ProductCategory:       data.ProductCategory,
	}

	r.db.Model(&addonDetails).Updates(addon)
	return r.GetAddon(int64(addonDetails.ID))
}

func (r *addonRepository) DeleteAddon(id int64) models.Addon {
	var addon models.Addon
	r.db.Where("ID=?", id).Delete(addon)
	return addon
}

// AddonCategory

type AddonCategoryRepository interface {
	GetListAddonCategories() []response.AddonCategoryResponse
}

type addonCategoryRepository struct {
	db *gorm.DB
}

func NewAddonCategoryRepository() AddonCategoryRepository {
	return &addonCategoryRepository{db: config.GetDB()}
}

func (r *addonCategoryRepository) GetListAddonCategories() []response.AddonCategoryResponse {
	var AddonCategories []models.AddonCategory
	r.db.Find(&AddonCategories)
	return utils.MapToResponseList(AddonCategories, utils.MapAddonCategoryToResponse)
}
