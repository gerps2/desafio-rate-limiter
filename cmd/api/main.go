package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gprudencio/rate-limiter/features/projects"
	"github.com/gprudencio/rate-limiter/features/tasks"
	"github.com/gprudencio/rate-limiter/features/users"
	sharedhttp "github.com/gprudencio/rate-limiter/shared/http"
)

func main() {
	app, err := InitializeApp()
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	app.Logger.Info("Application initialized successfully")

	router := app.Server.GetRouter()

	sharedhttp.SetupMiddlewares(router, app.Logger)

	router.Use(app.RateLimiterMiddleware.Handle())

	router.GET("/health", sharedhttp.HealthHandler)
	router.GET("/metrics", sharedhttp.MetricsHandler(app.MetricsCollector))

	api := router.Group("/api/v1")
	{
		users.RegisterUserRoutes(api, app.UsersController)
		projects.RegisterProjectRoutes(api, app.ProjectsController)
		tasks.RegisterTaskRoutes(api, app.TasksController)
	}

	go func() {
		if err := app.Server.Start(); err != nil {
			app.Logger.Error("Server failed to start: %v", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	app.Logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.Server.Shutdown(ctx); err != nil {
		app.Logger.Error("Server forced to shutdown: %v", err)
	}

	app.Logger.Info("Server exited")
}
