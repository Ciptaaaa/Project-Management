package seed

import (
	"log"
	"os"

	"github.com/Ciptaaaa/Project-Management.git/config"
	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/Ciptaaaa/Project-Management.git/utils"
	"github.com/google/uuid"
)

func SeedAdmin() {
	email := os.Getenv("ADMIN_EMAIL")
	rawPassword := os.Getenv("ADMIN_PASSWORD")
	if email == "" || rawPassword == "" {
		log.Println("ADMIN_EMAIL or ADMIN_PASSWORD not set; skipping admin seed")
		return
	}

	password, err := utils.HashPassword(rawPassword)
	if err != nil {
		log.Println("Failed to hash admin password", err)
		return
	}
	admin := models.User{
		Name:     "Super Admin",
		Email:    email,
		Password: password,
		Role:     "admin",
		PublicID: uuid.New(),
	}
	if err := config.DB.Where("email = ?", admin.Email).FirstOrCreate(&admin).Error; err != nil {
		log.Println("Failed to seed admin", err)
	} else {
		log.Println("Admin user seeded")
	}
}