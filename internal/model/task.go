package model

import (
	"time"

	"gorm.io/gorm"
)

type TaskStatus string
type TaskPriority int

const (
	StatusPending    TaskStatus = "pending"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"

	PriorityLow    TaskPriority = 1
	PriorityMedium TaskPriority = 2
	PriorityHigh   TaskPriority = 3
)

type Task struct {
	gorm.Model
	Title       string       `gorm:"not null"`
	Description string
	Status      TaskStatus   `gorm:"default:pending"`
	Priority    TaskPriority `gorm:"default:1"`
	DueDate     *time.Time
}
