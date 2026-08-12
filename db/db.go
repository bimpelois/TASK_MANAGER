package db

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"TASK_MANAGER/config"
	"Task_MANAGER/models"
)

var DB *gorm.DB

func Connect(cfg config.Config) {
	var err error
	DB, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to the database:", err)
	}


	if err = DB.AutoMigrate(&models.Task{}); err != nil {
		DB.AutoMigrate(&models.User{},&models.Task{})
		log.Fatal("Migration failed:", err)
	}	

	log.Println("Database connected and migrated")

	}

	Description string `json:"description"`
	Status string `json:"status"` gorm:"default:'pending'"`
}

type CreateTaskInput struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
}

type UpdateTaskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}