//	@title			Go PPMS API
//	@version		1.0
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	support@swagger.io

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

//	@host		localhost:8080
//	@BasePath	/

//	@securityDefinitions.basic	BasicAuth

// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Hyperscal-Solutions/ppms-golang/api/config"
	_ "github.com/Hyperscal-Solutions/ppms-golang/api/docs"
	"github.com/Hyperscal-Solutions/ppms-golang/api/routes"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"github.com/subosito/gotenv"
	httpSwagger "github.com/swaggo/http-swagger"
)

func init() {
	gotenv.Load()
}

func main() {
	appEnv := os.Getenv("APP_ENV")
	errorPath := os.Getenv("CONFIG_PATH")
	configPath := os.Getenv("ERROR_PATH")

	fmt.Printf("AppEnv %s\n ErrorPath %s\n ConfigPath %s\n", appEnv, errorPath, configPath)

	// Load the configuration
	config.LoadConfig()

	// Access the configuration values
	fmt.Printf("Server is running on %s:%d\n", config.AppConfig.Server.Host, config.AppConfig.Server.Port)
	fmt.Printf("Database: %s@%s:%d/%s\n", config.AppConfig.Database.User, config.AppConfig.Database.Host, config.AppConfig.Database.Port, config.AppConfig.Database.DBName)

	r := mux.NewRouter()

	// Serve Swagger UI
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	api := r.PathPrefix("/api").Subrouter()
	product := api.PathPrefix("/product").Subrouter()
	routes.AddonRoutes(product)

	// Enable CORS for all routes
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	// Wrap the router with the CORS middleware
	handler := c.Handler(r)

	//http.Handle("/", r)

	// Build the address string using the host and port from the config
	address := fmt.Sprintf("%s:%d", config.AppConfig.Server.Host, config.AppConfig.Server.Port)

	log.Fatal(http.ListenAndServe(address, handler))
}
