package models

import "gorm.io/gorm"

type Status string

const (
	StatusPending   Status = "pending"
	StatusInprogress Status = "in_progress"
	StatusDone Status = "done"
)

type Task struct {
	UserID      uint      `json:"user_id"gorm:"not null"`
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateTaskInput struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
}