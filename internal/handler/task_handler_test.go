package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"gin-practise/internal/apperror"
	"gin-practise/internal/dto"
	"gin-practise/internal/mocks"
	"gin-practise/internal/model"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type TaskHandlerSuite struct {
	suite.Suite
	mockSvc *mocks.TaskService
}

func (s *TaskHandlerSuite) SetupTest() {
	setupTestRouter(s.T())
	s.mockSvc = mockSvc
}

func TestTaskHandler(t *testing.T) {
	suite.Run(t, new(TaskHandlerSuite))
}

func (s *TaskHandlerSuite) TestList_OK() {
	tasks := []model.Task{{Title: "Task 1"}, {Title: "Task 2"}}
	s.mockSvc.On("List", mock.Anything, mock.AnythingOfType("dto.TaskFilter")).
		Return(tasks, int64(2), nil).Once()

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/tasks", nil)
	testRouter.ServeHTTP(w, req)

	s.Assert().Equal(http.StatusOK, w.Code)
	var resp dto.TaskListResponse
	s.Require().NoError(json.Unmarshal(w.Body.Bytes(), &resp))
	s.Assert().Equal(int64(2), resp.Total)
}

func (s *TaskHandlerSuite) TestGetByID_OK() {
	task := &model.Task{Title: "Test task"}
	task.ID = 1
	s.mockSvc.On("GetByID", mock.Anything, uint(1)).Return(task, nil).Once()

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/tasks/1", nil)
	testRouter.ServeHTTP(w, req)

	s.Assert().Equal(http.StatusOK, w.Code)
}

func (s *TaskHandlerSuite) TestGetByID_NotFound() {
	s.mockSvc.On("GetByID", mock.Anything, uint(99)).
		Return((*model.Task)(nil), apperror.ErrNotFound.WithDetail("task with id 99 does not exist")).Once()

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/tasks/99", nil)
	testRouter.ServeHTTP(w, req)

	s.Assert().Equal(http.StatusNotFound, w.Code)
	s.Assert().Contains(w.Header().Get("Content-Type"), "application/problem+json")
}

func (s *TaskHandlerSuite) TestGetByID_InvalidID() {
	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/tasks/abc", nil)
	testRouter.ServeHTTP(w, req)

	s.Assert().Equal(http.StatusBadRequest, w.Code)
}

func (s *TaskHandlerSuite) TestCreate_OK() {
	body := `{"title":"New task","priority":2}`
	s.mockSvc.On("Create", mock.Anything, mock.AnythingOfType("dto.CreateTaskRequest")).
		Return(&model.Task{Title: "New task"}, nil).Once()

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/tasks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	testRouter.ServeHTTP(w, req)

	s.Assert().Equal(http.StatusCreated, w.Code)
}

func (s *TaskHandlerSuite) TestCreate_MissingTitle() {
	body := `{"priority":2}`

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/tasks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	testRouter.ServeHTTP(w, req)

	s.Assert().Equal(http.StatusBadRequest, w.Code)
}

func (s *TaskHandlerSuite) TestDelete_OK() {
	s.mockSvc.On("Delete", mock.Anything, uint(1)).Return(nil).Once()

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodDelete, "/api/v1/tasks/1", nil)
	testRouter.ServeHTTP(w, req)

	s.Assert().Equal(http.StatusNoContent, w.Code)
}

func (s *TaskHandlerSuite) TestDelete_ServiceError() {
	s.mockSvc.On("Delete", mock.Anything, uint(1)).Return(errors.New("db error")).Once()

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodDelete, "/api/v1/tasks/1", nil)
	testRouter.ServeHTTP(w, req)

	s.Assert().Equal(http.StatusInternalServerError, w.Code)
}
