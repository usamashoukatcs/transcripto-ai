package models

import (
	"time"

	"github.com/usama1031/transcripto-ai/config"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	First_name    *string   `json:"first_name" validate:"required,min=2,max=100"`
	Last_name     *string   `json:"last_name" validate:"required,min=2,max=100"`
	Password      *string   `json:"password" validate:"required,min=6"`
	Email         *string   `json:"email" validate:"required"`
	Phone         *string   `json:"phone"`
	User_id       string    `json:"user_id"`
	User_type     *string   `json:"user_type"`
	Token         *string   `json:"token"`
	Refresh_Token *string   `json:"refresh_token"`
	Created_at    time.Time `json:"created_at"`
	Updated_at    time.Time `json:"updated_at"`
}

func FindUserByEmail(email string) (User, error) {
	var user User

	db := config.GetDB()
	result := db.Where("email = ?", email).First(&user)

	return user, result.Error
}
