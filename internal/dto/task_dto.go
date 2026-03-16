package dto

import (
	"time"

	"gin-practise/internal/model"
)

type CreateTaskRequest struct {
	Title       string             `json:"title"    binding:"required,max=255"`
	Description string             `json:"description"`
	Priority    model.TaskPriority `json:"priority" binding:"omitempty,min=1,max=3"`
	DueDate     *time.Time         `json:"due_date"`
}

type UpdateTaskRequest struct {
	Title       string             `json:"title"    binding:"required,max=255"`
	Description string             `json:"description"`
	Priority    model.TaskPriority `json:"priority" binding:"omitempty,min=1,max=3"`
	DueDate     *time.Time         `json:"due_date"`
}

type UpdateStatusRequest struct {
	Status model.TaskStatus `json:"status" binding:"required,oneof=pending in_progress done"`
}

type TaskFilter struct {
	Status   model.TaskStatus   `form:"status"    binding:"omitempty,oneof=pending in_progress done"`
	Priority model.TaskPriority `form:"priority"  binding:"omitempty,min=1,max=3"`
	Page     int                `form:"page,default=1"     binding:"min=1"`
	PageSize int                `form:"page_size,default=10" binding:"min=1,max=50"`
}

type TaskListResponse struct {
	Items    []model.Task `json:"items"`
	Total    int64        `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
}
