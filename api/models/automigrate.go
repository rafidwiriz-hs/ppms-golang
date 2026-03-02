package models

import (
	"github.com/Hyperscal-Solutions/ppms-golang/api/config"
	"gorm.io/gorm"
)

var db *gorm.DB

func init() {
	config.Connect()
	db = config.GetDB()

	db.AutoMigrate(&Addon{})
	db.AutoMigrate(&AddonCategory{})
}
