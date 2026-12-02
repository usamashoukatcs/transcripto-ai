package models

import (
	"github.com/usama1031/transcripto-ai/config"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	First_name    *string          `json:"first_name" validate:"required,min=2,max=100"`
	Last_name     *string          `json:"last_name" validate:"required,min=2,max=100"`
	Password      *string          `json:"password" validate:"required,min=6"`
	Email         *string          `json:"email" validate:"required,email"`
	Phone         *string          `json:"phone"`
	User_id       string           `json:"user_id"`
	User_type     *string          `json:"user_type"`
	Transcripts   []Transcriptions `gorm:"foreignKey:UserID" json:"transcripts"`
	Token         *string          `json:"token"`
	Refresh_Token *string          `json:"refresh_token"`
}

type Transcriptions struct {
	ID           uint `gorm:"primaryKey"`
	TranscriptID string
	Text         string
	Summary      string
	UserID       uint
}

func FindUserByEmail(email string) (User, error) {
	var user User

	db := config.GetDB()
	result := db.Preload("Transcripts").Where("email = ?", email).First(&user)

	return user, result.Error
}
