package models

import "gorm.io/gorm"

type Job struct {
	gorm.Model
	UserId     string
	Transcript string `gorm:"type:text"`
	Summary    string `gorm:"type:text"`
	Status     string
}
