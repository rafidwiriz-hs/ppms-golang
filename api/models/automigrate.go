package models

import (
	"github.com/Hyperscal-Solutions/ppms-golang/api/config"
	"github.com/jinzhu/gorm"
)

var db *gorm.DB

func init() {
	config.Connect()
	db = config.GetDB()

	db.AutoMigrate(&Addon{})
	db.AutoMigrate(&AddonCategory{})
}
