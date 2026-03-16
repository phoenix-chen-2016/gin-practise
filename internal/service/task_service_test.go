package service_test

import (
	"context"
	"errors"
	"testing"

	"gin-practise/internal/apperror"
	"gin-practise/internal/dto"
	"gin-practise/internal/mocks"
	"gin-practise/internal/model"
	"gin-practise/internal/service"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type TaskServiceSuite struct {
	suite.Suite
	mockRepo *mocks.TaskRepository
	svc      service.TaskService
}

func (s *TaskServiceSuite) SetupTest() {
	s.mockRepo = mocks.NewTaskRepository(s.T())
	s.svc = service.NewTaskService(s.mockRepo)
}

func TestTaskService(t *testing.T) {
	suite.Run(t, new(TaskServiceSuite))
}

func (s *TaskServiceSuite) TestGetByID_Found() {
	expected := &model.Task{Title: "Test"}
	expected.ID = 1
	s.mockRepo.On("GetByID", mock.Anything, uint(1)).Return(expected, nil)

	task, err := s.svc.GetByID(context.Background(), 1)

	s.Require().NoError(err)
	s.Assert().Equal(expected.ID, task.ID)
}

func (s *TaskServiceSuite) TestGetByID_NotFound() {
	s.mockRepo.On("GetByID", mock.Anything, uint(99)).Return((*model.Task)(nil), nil)

	_, err := s.svc.GetByID(context.Background(), 99)

	s.Require().Error(err)
	var appErr *apperror.AppError
	s.Assert().True(errors.As(err, &appErr))
	s.Assert().Equal(404, appErr.HTTPStatus)
}

func (s *TaskServiceSuite) TestCreate() {
	req := dto.CreateTaskRequest{Title: "New task", Priority: model.PriorityHigh}
	s.mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(t *model.Task) bool {
		return t.Title == "New task" && t.Priority == model.PriorityHigh
	})).Return(&model.Task{Title: "New task", Priority: model.PriorityHigh}, nil)

	task, err := s.svc.Create(context.Background(), req)

	s.Require().NoError(err)
	s.Assert().Equal("New task", task.Title)
}

func (s *TaskServiceSuite) TestCreate_DefaultPriority() {
	req := dto.CreateTaskRequest{Title: "Task"}
	s.mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(t *model.Task) bool {
		return t.Priority == model.PriorityLow
	})).Return(&model.Task{Title: "Task", Priority: model.PriorityLow}, nil)

	task, err := s.svc.Create(context.Background(), req)

	s.Require().NoError(err)
	s.Assert().Equal(model.PriorityLow, task.Priority)
}

func (s *TaskServiceSuite) TestUpdate_NotFound() {
	s.mockRepo.On("GetByID", mock.Anything, uint(99)).Return((*model.Task)(nil), nil)

	_, err := s.svc.Update(context.Background(), 99, dto.UpdateTaskRequest{Title: "x"})

	s.Require().Error(err)
	var appErr *apperror.AppError
	s.Assert().True(errors.As(err, &appErr))
	s.Assert().Equal(404, appErr.HTTPStatus)
}

func (s *TaskServiceSuite) TestUpdateStatus() {
	existing := &model.Task{Title: "Task", Status: model.StatusPending}
	existing.ID = 1
	s.mockRepo.On("GetByID", mock.Anything, uint(1)).Return(existing, nil)
	s.mockRepo.On("Update", mock.Anything, mock.MatchedBy(func(t *model.Task) bool {
		return t.Status == model.StatusDone
	})).Return(&model.Task{Status: model.StatusDone}, nil)

	task, err := s.svc.UpdateStatus(context.Background(), 1, dto.UpdateStatusRequest{Status: model.StatusDone})

	s.Require().NoError(err)
	s.Assert().Equal(model.StatusDone, task.Status)
}

func (s *TaskServiceSuite) TestDelete_RepoError() {
	existing := &model.Task{Title: "Task"}
	existing.ID = 1
	s.mockRepo.On("GetByID", mock.Anything, uint(1)).Return(existing, nil)
	s.mockRepo.On("Delete", mock.Anything, uint(1)).Return(errors.New("db error"))

	err := s.svc.Delete(context.Background(), 1)

	s.Require().Error(err)
}
