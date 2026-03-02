package config

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var db *gorm.DB

// Connect initializes the database connection using the configuration
func Connect() {
	LoadConfig() // Ensure the configuration is loaded

	// Access the database configuration
	dbConfig := AppConfig.Database

	fmt.Println("DB Connection : ", dbConfig.ConnectionString)

	d, err := gorm.Open(mysql.Open(dbConfig.ConnectionString), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	db = d
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return db
}
