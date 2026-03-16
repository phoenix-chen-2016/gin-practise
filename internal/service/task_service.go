package service

import (
	"context"
	"fmt"
	"gin-practise/internal/apperror"
	"gin-practise/internal/dto"
	"gin-practise/internal/model"
	"gin-practise/internal/repository"
)

type taskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) List(ctx context.Context, filter dto.TaskFilter) ([]model.Task, int64, error) {
	return s.repo.List(ctx, filter)
}

func (s *taskService) GetByID(ctx context.Context, id uint) (*model.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, apperror.ErrNotFound.WithDetail(fmt.Sprintf("task with id %d does not exist", id))
	}
	return task, nil
}

func (s *taskService) Create(ctx context.Context, req dto.CreateTaskRequest) (*model.Task, error) {
	priority := req.Priority
	if priority == 0 {
		priority = model.PriorityLow
	}

	task := &model.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      model.StatusPending,
		Priority:    priority,
		DueDate:     req.DueDate,
	}
	return s.repo.Create(ctx, task)
}

func (s *taskService) Update(ctx context.Context, id uint, req dto.UpdateTaskRequest) (*model.Task, error) {
	task, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	task.Title = req.Title
	task.Description = req.Description
	if req.Priority != 0 {
		task.Priority = req.Priority
	}
	task.DueDate = req.DueDate

	return s.repo.Update(ctx, task)
}

func (s *taskService) UpdateStatus(ctx context.Context, id uint, req dto.UpdateStatusRequest) (*model.Task, error) {
	task, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	task.Status = req.Status
	return s.repo.Update(ctx, task)
}

func (s *taskService) Delete(ctx context.Context, id uint) error {
	if _, err := s.GetByID(ctx, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}
