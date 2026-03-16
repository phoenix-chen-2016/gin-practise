package service

import (
	"context"
	"gin-practise/internal/dto"
	"gin-practise/internal/model"
)

type TaskService interface {
	List(ctx context.Context, filter dto.TaskFilter) ([]model.Task, int64, error)
	GetByID(ctx context.Context, id uint) (*model.Task, error)
	Create(ctx context.Context, req dto.CreateTaskRequest) (*model.Task, error)
	Update(ctx context.Context, id uint, req dto.UpdateTaskRequest) (*model.Task, error)
	UpdateStatus(ctx context.Context, id uint, req dto.UpdateStatusRequest) (*model.Task, error)
	Delete(ctx context.Context, id uint) error
}
