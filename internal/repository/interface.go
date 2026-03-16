package repository

import (
	"context"
	"gin-practise/internal/dto"
	"gin-practise/internal/model"
)

type TaskRepository interface {
	List(ctx context.Context, filter dto.TaskFilter) ([]model.Task, int64, error)
	GetByID(ctx context.Context, id uint) (*model.Task, error)
	Create(ctx context.Context, task *model.Task) (*model.Task, error)
	Update(ctx context.Context, task *model.Task) (*model.Task, error)
	Delete(ctx context.Context, id uint) error
}
