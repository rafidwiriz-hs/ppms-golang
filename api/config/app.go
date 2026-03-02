package config

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

// Connect initializes the database connection using the configuration
func Connect() {
	LoadConfig() // Ensure the configuration is loaded

	// Access the database configuration
	dbConfig := AppConfig.Database

	fmt.Println("DB Connection : ", dbConfig.ConnectionString)

	var dbDriver gorm.Dialector
	switch dbConfig.Driver {
	case "mysql":
		dbDriver = mysql.Open(dbConfig.ConnectionString)
	case "postgresql":
		dbDriver = postgres.Open(dbConfig.ConnectionString)
	}

	d, err := gorm.Open(dbDriver, &gorm.Config{})
	if err != nil {
		panic(err)
	}
	db = d
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return db
}
