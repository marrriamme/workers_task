package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"queue-worker/config"
	taskRepo "queue-worker/internal/repository/task"
	"queue-worker/internal/transport/middleware"
	"queue-worker/internal/transport/task"
	taskUs "queue-worker/internal/usecase/task"
	"syscall"
	"time"
)

type App struct {
	config      *config.Config
	httpServer  *http.Server
	taskUsecase taskUs.TaskUsecase
}

func NewApp(cfg *config.Config) (*App, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	if cfg.Workers <= 0 {
		return nil, fmt.Errorf("invalid number of workers: %d", cfg.Workers)
	}
	if cfg.QueueSize <= 0 {
		return nil, fmt.Errorf("invalid queue size: %d", cfg.QueueSize)
	}
	if cfg.HTTPPort <= 0 || cfg.HTTPPort > 65535 {
		return nil, fmt.Errorf("invalid HTTP port: %d", cfg.HTTPPort)
	}

	taskRepo := taskRepo.NewInMemoryTaskRepository()
	taskUsecase := taskUs.NewTaskUsecase(taskRepo)
	taskService := task.NewHandler(taskUsecase)

	router := http.NewServeMux()
	router.HandleFunc("POST /enqueue", taskService.Enqueue)
	router.HandleFunc("GET /healthz", taskService.Healthz)
	router.HandleFunc("GET /tasks/{id}", taskService.GetTaskStatus)
	router.HandleFunc("GET /tasks", taskService.GetAllTasks)

	httpHandler := middleware.LoggingMiddleware(router)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler: httpHandler,
	}

	return &App{
		config:      cfg,
		httpServer:  server,
		taskUsecase: taskUsecase,
	}, nil
}

func (a *App) Run() {
	ctx := context.Background()
	a.taskUsecase.ProcessTasks(ctx, a.config.Workers, a.config.QueueSize)

	go func() {
		log.Printf("server starting on port %d", a.config.HTTPPort)
		if err := a.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	a.waitForShutdown()
}

func (a *App) waitForShutdown() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.httpServer.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	a.taskUsecase.Shutdown()

	log.Println("application shutdown complete")
}
