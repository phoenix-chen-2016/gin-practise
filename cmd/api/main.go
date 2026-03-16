// @title           Task Manager API
// @version         1.0
// @description     Gin 練習專案：任務管理 REST API
// @host            localhost:8080
// @BasePath        /api/v1

package main

import (
	_ "gin-practise/docs"

	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gin-practise/internal/config"
	"gin-practise/internal/database"
	"gin-practise/internal/handler"
	"gin-practise/internal/repository"
	"gin-practise/internal/router"
	"gin-practise/internal/service"
	"gin-practise/internal/telemetry"

	"go.opentelemetry.io/contrib/bridges/otelslog"
)

func main() {
	cfg := config.Load()

	shutdownTelemetry := telemetry.Setup("gin-practise")
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = shutdownTelemetry(ctx)
	}()

	logger := slog.New(otelslog.NewHandler("gin-practise"))

	db, err := database.New(cfg.DBPath)
	if err != nil {
		logger.Error("failed to connect database", slog.String("error", err.Error()))
		os.Exit(1)
	}

	taskRepo := repository.NewTaskRepository(db)
	taskSvc := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskSvc)

	r := router.Setup(taskHandler)

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	go func() {
		logger.Info("server starting", slog.String("port", cfg.ServerPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server forced to shutdown", slog.String("error", err.Error()))
	}
}
