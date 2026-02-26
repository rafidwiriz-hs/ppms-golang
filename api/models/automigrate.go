package models

import (
	"git.convergeict.com/firing-squad/PPMS-v3/api/config"
	"github.com/jinzhu/gorm"
)

var db *gorm.DB

func init() {
	config.Connect()
	db = config.GetDB()

	db.AutoMigrate(&Addon{})
	db.AutoMigrate(&AddonCategory{})
}
