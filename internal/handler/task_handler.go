package handler

import (
	"net/http"
	"strconv"

	"gin-practise/internal/apperror"
	"gin-practise/internal/dto"
	"gin-practise/internal/service"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	svc service.TaskService
}

func NewTaskHandler(svc service.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

// List godoc
// @Summary     取得任務列表
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       status    query    string  false  "狀態篩選"  Enums(pending, in_progress, done)
// @Param       priority  query    int     false  "優先級篩選"  Enums(1, 2, 3)
// @Param       page      query    int     false  "頁碼"      default(1)
// @Param       page_size query    int     false  "每頁筆數"   default(10)
// @Success     200  {object}  dto.TaskListResponse
// @Failure     400  {object}  apperror.ProblemDetail
// @Router      /tasks [get]
func (h *TaskHandler) List(c *gin.Context) {
	var filter dto.TaskFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		panic(apperror.ErrBadRequest.WithDetail(err.Error()))
	}

	tasks, total, err := h.svc.List(c.Request.Context(), filter)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, dto.TaskListResponse{
		Items:    tasks,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	})
}

// GetByID godoc
// @Summary     取得單筆任務
// @Tags        tasks
// @Produce     json
// @Param       id   path      int  true  "Task ID"
// @Success     200  {object}  model.Task
// @Failure     400  {object}  apperror.ProblemDetail
// @Failure     404  {object}  apperror.ProblemDetail
// @Router      /tasks/{id} [get]
func (h *TaskHandler) GetByID(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		panic(err)
	}

	task, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, task)
}

// Create godoc
// @Summary     建立任務
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       body  body      dto.CreateTaskRequest  true  "任務資料"
// @Success     201   {object}  model.Task
// @Failure     400   {object}  apperror.ProblemDetail
// @Router      /tasks [post]
func (h *TaskHandler) Create(c *gin.Context) {
	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		panic(apperror.ErrBadRequest.WithDetail(err.Error()))
	}

	task, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusCreated, task)
}

// Update godoc
// @Summary     更新任務
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       id    path      int                    true  "Task ID"
// @Param       body  body      dto.UpdateTaskRequest  true  "任務資料"
// @Success     200   {object}  model.Task
// @Failure     400   {object}  apperror.ProblemDetail
// @Failure     404   {object}  apperror.ProblemDetail
// @Router      /tasks/{id} [put]
func (h *TaskHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		panic(err)
	}

	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		panic(apperror.ErrBadRequest.WithDetail(err.Error()))
	}

	task, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, task)
}

// UpdateStatus godoc
// @Summary     更新任務狀態
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       id    path      int                      true  "Task ID"
// @Param       body  body      dto.UpdateStatusRequest  true  "狀態資料"
// @Success     200   {object}  model.Task
// @Failure     400   {object}  apperror.ProblemDetail
// @Failure     404   {object}  apperror.ProblemDetail
// @Router      /tasks/{id}/status [patch]
func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		panic(err)
	}

	var req dto.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		panic(apperror.ErrBadRequest.WithDetail(err.Error()))
	}

	task, err := h.svc.UpdateStatus(c.Request.Context(), id, req)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, task)
}

// Delete godoc
// @Summary     刪除任務
// @Tags        tasks
// @Param       id   path  int  true  "Task ID"
// @Success     204
// @Failure     400  {object}  apperror.ProblemDetail
// @Failure     404  {object}  apperror.ProblemDetail
// @Router      /tasks/{id} [delete]
func (h *TaskHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		panic(err)
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		panic(err)
	}

	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context) (uint, error) {
	raw := c.Param("id")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, apperror.ErrBadRequest.WithDetail("id must be a positive integer")
	}
	return uint(id), nil
}
