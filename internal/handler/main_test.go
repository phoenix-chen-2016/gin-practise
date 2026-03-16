package handler_test

import (
	"gin-practise/internal/handler"
	"gin-practise/internal/mocks"
	"gin-practise/internal/router"
	"testing"

	"github.com/gin-gonic/gin"
)

var (
	mockSvc     *mocks.TaskService
	testHandler *handler.TaskHandler
	testRouter  *gin.Engine
)

func setupTestRouter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockSvc = mocks.NewTaskService(t)
	testHandler = handler.NewTaskHandler(mockSvc)
	testRouter = router.Setup(testHandler)
}
