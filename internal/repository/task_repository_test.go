package repository_test

import (
	"context"
	"testing"
	"time"

	"gin-practise/internal/dto"
	"gin-practise/internal/testutil"
	"gin-practise/internal/model"
	"gin-practise/internal/repository"

	"github.com/stretchr/testify/suite"
)

type TaskRepoSuite struct {
	suite.Suite
	repo repository.TaskRepository
}

func (s *TaskRepoSuite) SetupTest() {
	db := testutil.NewInMemoryDB()
	s.repo = repository.NewTaskRepository(db)
}

func TestTaskRepository(t *testing.T) {
	suite.Run(t, new(TaskRepoSuite))
}

func (s *TaskRepoSuite) TestCreate() {
	task, err := s.repo.Create(context.Background(), &model.Task{
		Title:    "Buy milk",
		Status:   model.StatusPending,
		Priority: model.PriorityMedium,
	})

	s.Require().NoError(err)
	s.Assert().NotZero(task.ID)
	s.Assert().Equal("Buy milk", task.Title)
	s.Assert().Equal(model.StatusPending, task.Status)
}

func (s *TaskRepoSuite) TestGetByID_Found() {
	created, _ := s.repo.Create(context.Background(), &model.Task{Title: "Test task"})

	task, err := s.repo.GetByID(context.Background(), created.ID)

	s.Require().NoError(err)
	s.Require().NotNil(task)
	s.Assert().Equal(created.ID, task.ID)
	s.Assert().Equal("Test task", task.Title)
}

func (s *TaskRepoSuite) TestGetByID_NotFound() {
	task, err := s.repo.GetByID(context.Background(), 99999)

	s.Require().NoError(err)
	s.Assert().Nil(task)
}

func (s *TaskRepoSuite) TestList_NoFilter() {
	s.repo.Create(context.Background(), &model.Task{Title: "Task 1", Status: model.StatusPending})
	s.repo.Create(context.Background(), &model.Task{Title: "Task 2", Status: model.StatusDone})

	tasks, total, err := s.repo.List(context.Background(), dto.TaskFilter{Page: 1, PageSize: 10})

	s.Require().NoError(err)
	s.Assert().Equal(int64(2), total)
	s.Assert().Len(tasks, 2)
}

func (s *TaskRepoSuite) TestList_FilterByStatus() {
	s.repo.Create(context.Background(), &model.Task{Title: "Task 1", Status: model.StatusPending})
	s.repo.Create(context.Background(), &model.Task{Title: "Task 2", Status: model.StatusDone})

	tasks, total, err := s.repo.List(context.Background(), dto.TaskFilter{
		Status:   model.StatusPending,
		Page:     1,
		PageSize: 10,
	})

	s.Require().NoError(err)
	s.Assert().Equal(int64(1), total)
	s.Assert().Len(tasks, 1)
	s.Assert().Equal("Task 1", tasks[0].Title)
}

func (s *TaskRepoSuite) TestList_Pagination() {
	for i := 0; i < 5; i++ {
		s.repo.Create(context.Background(), &model.Task{Title: "Task"})
	}

	tasks, total, err := s.repo.List(context.Background(), dto.TaskFilter{Page: 1, PageSize: 2})

	s.Require().NoError(err)
	s.Assert().Equal(int64(5), total)
	s.Assert().Len(tasks, 2)
}

func (s *TaskRepoSuite) TestUpdate() {
	due := time.Now().Add(24 * time.Hour)
	created, _ := s.repo.Create(context.Background(), &model.Task{Title: "Old title"})

	created.Title = "New title"
	created.DueDate = &due
	updated, err := s.repo.Update(context.Background(), created)

	s.Require().NoError(err)
	s.Assert().Equal("New title", updated.Title)
	s.Assert().NotNil(updated.DueDate)
}

func (s *TaskRepoSuite) TestDelete() {
	created, _ := s.repo.Create(context.Background(), &model.Task{Title: "To be deleted"})

	err := s.repo.Delete(context.Background(), created.ID)
	s.Require().NoError(err)

	task, err := s.repo.GetByID(context.Background(), created.ID)
	s.Require().NoError(err)
	s.Assert().Nil(task)
}
