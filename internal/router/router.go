package router

import (
	"errors"
	"log/slog"

	"gin-practise/internal/apperror"
	"gin-practise/internal/handler"
	"gin-practise/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func Setup(taskHandler *handler.TaskHandler) *gin.Engine {
	r := gin.New()
	r.Use(otelgin.Middleware("gin-practise"))
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())
	r.Use(gin.CustomRecovery(globalErrorHandler))

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		tasks := v1.Group("/tasks")
		tasks.GET("", taskHandler.List)
		tasks.POST("", taskHandler.Create)
		tasks.GET("/:id", taskHandler.GetByID)
		tasks.PUT("/:id", taskHandler.Update)
		tasks.PATCH("/:id/status", taskHandler.UpdateStatus)
		tasks.DELETE("/:id", taskHandler.Delete)
	}

	return r
}

func globalErrorHandler(c *gin.Context, recovered any) {
	logger := slog.New(otelslog.NewHandler("gin-practise"))

	var appErr *apperror.AppError

	switch v := recovered.(type) {
	case *apperror.AppError:
		appErr = v
	case error:
		if errors.As(v, &appErr) {
			break
		}
		logger.ErrorContext(c.Request.Context(), "unexpected error",
			slog.String("error", v.Error()),
			slog.String("path", c.Request.URL.Path),
		)
		appErr = apperror.ErrInternal.WithDetail("an unexpected error occurred")
	default:
		logger.ErrorContext(c.Request.Context(), "panic recovered",
			slog.Any("error", recovered),
			slog.String("path", c.Request.URL.Path),
		)
		appErr = apperror.ErrInternal.WithDetail("an unexpected error occurred")
	}

	if appErr.HTTPStatus >= 500 {
		logger.ErrorContext(c.Request.Context(), "server error",
			slog.String("title", appErr.Title),
			slog.String("detail", appErr.Detail),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", appErr.HTTPStatus),
		)
	}

	c.Header("Content-Type", "application/problem+json")
	c.JSON(appErr.HTTPStatus, gin.H{
		"type":     "about:blank",
		"title":    appErr.Title,
		"status":   appErr.HTTPStatus,
		"detail":   appErr.Detail,
		"instance": c.Request.URL.Path,
	})
}
