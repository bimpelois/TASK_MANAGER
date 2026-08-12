package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name string `json:"Name" gorm:"not null"`
	Email    string `json:"email" gorm:"uniqueindex;not null"`
	Password string `json:"-"`
} 

type RegisterInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}


