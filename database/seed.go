package database

import (
	"log"

	"halogold-backend-api/entity"

	"gorm.io/gorm"
)

func Seed(db *gorm.DB) {
	var count int64
	db.Model(&entity.User{}).Count(&count)
	if count > 0 {
		return
	}

	user := entity.User{Nama: "John Doe", Email: "john@example.com"}
	if err := db.Create(&user).Error; err != nil {
		log.Printf("Warning: failed to seed default user: %v", err)
		return
	}
	log.Printf("Default user created: ID=%d, Nama=%s", user.ID, user.Nama)
}
