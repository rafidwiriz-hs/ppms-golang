package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Hyperscal-Solutions/ppms-golang/api/models"
	"github.com/Hyperscal-Solutions/ppms-golang/api/models/request"
	"github.com/Hyperscal-Solutions/ppms-golang/api/models/response"
	"github.com/Hyperscal-Solutions/ppms-golang/api/repository"
	"github.com/Hyperscal-Solutions/ppms-golang/api/utils"
	"github.com/gorilla/mux"
)

type AddonController struct {
	AddonRepo repository.AddonRepository
}

func NewAddonController(addonRepo repository.AddonRepository) *AddonController {
	return &AddonController{AddonRepo: addonRepo}
}

// Addon godoc
//
//	@Summary		Get Addon List
//	@Description	Get Addon List
//	@Tags			Addon
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	response.ResponseModelList[[]response.AddonResponse]
//	@Security		BearerAuth
//	@Router			/api/product/addon/ [get]
func (c *AddonController) GetListAddons(w http.ResponseWriter, r *http.Request) {
	fmt.Println("API : GetListAddons")
	var pagination models.Pagination

	pagination.Limit, _ = strconv.Atoi(r.URL.Query().Get("page_size"))
	pagination.Page, _ = strconv.Atoi(r.URL.Query().Get("page"))

	paginationResponse, _ := c.AddonRepo.GetListAddons(pagination)

	res, _ := json.Marshal((response.GetResponseModel(paginationResponse.Rows, int(paginationResponse.TotalRows), paginationResponse.GetNextPage(), paginationResponse.GetPreviousPage())))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

// Addon godoc
//
//	@Summary		Create Addon
//	@Description	Create Addon
//	@Tags			Addon
//	@Accept			json
//	@Produce		json
//	@Param			addon	body		request.AddonRequest	true	"Addon model"
//	@Success		200		{object}	response.AddonResponse
//	@Security		BearerAuth
//	@Router			/api/product/addon/  [post]
func (c *AddonController) CreateAddon(w http.ResponseWriter, r *http.Request) {
	CreateAddon := &request.AddonRequest{}
	utils.ParseBody(r, CreateAddon)
	a := c.AddonRepo.CreateAddon(*CreateAddon)

	res, _ := json.Marshal(a)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

// Addon godoc
//
//	@Summary		Get Addon By ID
//	@Description	Get Addon By ID
//	@Tags			Addon
//	@Param			addonId	path	string	true	"Addon ID"
//	@Produce		json
//	@Success		200	{object}	response.AddonResponse
//	@Security		BearerAuth
//	@Router			/api/product/addon/{addonId} [get]
func (c *AddonController) GetAddon(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	addonId := vars["addonId"]
	ID, err := strconv.ParseInt(addonId, 0, 0)
	if err != nil {
		fmt.Println("error while parsing")
	}
	addonDetails := c.AddonRepo.GetAddon(ID)
	res, _ := json.Marshal(addonDetails)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

// Addon godoc
//
//	@Summary		Update Addon By ID
//	@Description	Update Addon By ID
//	@Tags			Addon
//	@Param			addonId	path	string	true	"Addon ID"
//	@Produce		json
//	@Success		200	{object}	response.AddonResponse
//	@Security		BearerAuth
//	@Router			/api/product/addon/{addonId} [put]
func (c *AddonController) UpdateAddon(w http.ResponseWriter, r *http.Request) {
	var updateAddon = &request.AddonRequest{}
	utils.ParseBody(r, updateAddon)
	vars := mux.Vars(r)
	addonId := vars["addonId"]
	ID, err := strconv.ParseInt(addonId, 0, 0)
	if err != nil {
		fmt.Println("error while parsing")
	}
	addonDetails := c.AddonRepo.UpdateAddon(ID, updateAddon)
	res, _ := json.Marshal(addonDetails)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

// Addon godoc
//
//	@Summary		Delete Addon By ID
//	@Description	Delete Addon By ID
//	@Tags			Addon
//	@Param			addonId	path	string	true	"Addon ID"
//	@Produce		json
//	@Security		BearerAuth
//	@Router			/api/product/addon/{addonId} [delete]
func (c *AddonController) DeleteAddon(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	addonId := vars["addonId"]
	ID, err := strconv.ParseInt(addonId, 0, 0)
	if err != nil {
		fmt.Println("error while parsing")
	}
	addon := c.AddonRepo.DeleteAddon(ID)
	//res, _ := json.Marshal(addon)
	res, _ := json.Marshal(addon)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

type AddonCategoryController struct {
	AddonCategoryRepo repository.AddonCategoryRepository
}

func NewAddonCategoryController(addonCategoryRepo repository.AddonCategoryRepository) *AddonCategoryController {
	return &AddonCategoryController{AddonCategoryRepo: addonCategoryRepo}
}

// Addon godoc
//
//	@Summary		Get AddonCategory List
//	@Description	Get AddonCategory List
//	@Tags			Addon
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	response.ResponseModelList[[]response.AddonCategoryResponse]
//	@Security		BearerAuth
//	@Router			/api/product/addon/categories/ [get]
func (c *AddonCategoryController) GetListAddonCategories(w http.ResponseWriter, r *http.Request) {
	fmt.Println("API : GetListAddonCategories")
	newAddonCategories := c.AddonCategoryRepo.GetListAddonCategories()

	count := len(newAddonCategories)
	res, _ := json.Marshal((response.GetResponseModel(newAddonCategories, count, nil, nil)))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}
