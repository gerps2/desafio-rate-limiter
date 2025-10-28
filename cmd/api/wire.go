//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/gprudencio/rate-limiter/features/projects"
	"github.com/gprudencio/rate-limiter/features/tasks"
	"github.com/gprudencio/rate-limiter/features/users"
	"github.com/gprudencio/rate-limiter/shared/config"
	sharedhttp "github.com/gprudencio/rate-limiter/shared/http"
	"github.com/gprudencio/rate-limiter/shared/logger"
	"github.com/gprudencio/rate-limiter/shared/middleware/ratelimiter"
	rl "github.com/gprudencio/rate-limiter/shared/ratelimiter"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/algorithms"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/metrics"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
)

type Application struct {
	Server                *sharedhttp.Server
	Config                *config.Config
	Logger                logger.Logger
	RateLimiterMiddleware *ratelimiter.Middleware
	UsersController       *users.UsersController
	ProjectsController    *projects.ProjectsController
	TasksController       *tasks.TasksController
	MetricsCollector      *metrics.MetricsCollector
}

func InitializeApp() (*Application, error) {
	wire.Build(
		config.Load,
		logger.New,
		storage.NewStorage,
		algorithms.NewAlgorithm,
		rl.NewRateLimiter,
		metrics.NewMetricsCollector,
		ratelimiter.NewMiddleware,
		sharedhttp.NewServer,
		users.NewInMemoryUserRepository,
		wire.Bind(new(users.UserRepository), new(*users.InMemoryUserRepository)),
		users.NewUserUseCases,
		users.NewUsersController,
		projects.NewInMemoryProjectRepository,
		wire.Bind(new(projects.ProjectRepository), new(*projects.InMemoryProjectRepository)),
		projects.NewProjectUseCases,
		projects.NewProjectsController,
		tasks.NewInMemoryTaskRepository,
		wire.Bind(new(tasks.TaskRepository), new(*tasks.InMemoryTaskRepository)),
		tasks.NewTaskUseCases,
		tasks.NewTasksController,
		wire.Struct(new(Application), "*"),
	)
	return &Application{}, nil
}
