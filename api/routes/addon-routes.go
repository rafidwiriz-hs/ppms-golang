package routes

import (
	"github.com/Hyperscal-Solutions/ppms-golang/api/controllers"
	"github.com/Hyperscal-Solutions/ppms-golang/api/repository"
	"github.com/gorilla/mux"
)

var AddonRoutes = func(router *mux.Router) {
	// Initialize repository and controller
	addonRepo := repository.NewAddonRepository()
	addonController := controllers.NewAddonController(addonRepo)

	//userRepo := repository.NewUserRepository()

	api := router.PathPrefix("/addon").Subrouter()
	//api.Use(middlewares.BearerTokenMiddleware(userRepo))

	api.HandleFunc("/", addonController.GetListAddons).Methods("GET")
	api.HandleFunc("/", addonController.CreateAddon).Methods("POST")
	api.HandleFunc("/{addonId}", addonController.GetAddon).Methods("GET")
	//api.HandleFunc("/{addonId}", addonController.UpdateAddon).Methods("PUT")
	//api.HandleFunc("/{addonId}", addonController.DeleteAddon).Methods("DELETE")

}
