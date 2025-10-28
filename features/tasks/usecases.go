package tasks

import (
	"time"

	"github.com/google/uuid"
	"github.com/gprudencio/rate-limiter/shared/domain"
)

type CreateTaskInput struct {
	Title       string            `json:"title" binding:"required"`
	Description string            `json:"description"`
	Status      domain.TaskStatus `json:"status"`
	ProjectID   string            `json:"project_id" binding:"required"`
	AssigneeID  string            `json:"assignee_id"`
}

type UpdateTaskInput struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      domain.TaskStatus `json:"status"`
	AssigneeID  string            `json:"assignee_id"`
}

type UpdateTaskStatusInput struct {
	Status domain.TaskStatus `json:"status" binding:"required"`
}

type TaskUseCases struct {
	repo TaskRepository
}

func NewTaskUseCases(repo TaskRepository) *TaskUseCases {
	return &TaskUseCases{repo: repo}
}

func (uc *TaskUseCases) CreateTask(input CreateTaskInput) (*domain.Task, error) {
	now := time.Now()
	status := input.Status
	if status == "" {
		status = domain.TaskStatusTodo
	}

	task := &domain.Task{
		ID:          uuid.New().String(),
		Title:       input.Title,
		Description: input.Description,
		Status:      status,
		ProjectID:   input.ProjectID,
		AssigneeID:  input.AssigneeID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := uc.repo.Create(task); err != nil {
		return nil, err
	}

	return task, nil
}

func (uc *TaskUseCases) GetTask(id string) (*domain.Task, error) {
	return uc.repo.GetByID(id)
}

func (uc *TaskUseCases) ListTasks() ([]*domain.Task, error) {
	return uc.repo.List()
}

func (uc *TaskUseCases) UpdateTask(id string, input UpdateTaskInput) (*domain.Task, error) {
	task, err := uc.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if input.Title != "" {
		task.Title = input.Title
	}
	if input.Description != "" {
		task.Description = input.Description
	}
	if input.Status != "" {
		task.Status = input.Status
	}
	if input.AssigneeID != "" {
		task.AssigneeID = input.AssigneeID
	}
	task.UpdatedAt = time.Now()

	if err := uc.repo.Update(task); err != nil {
		return nil, err
	}

	return task, nil
}

func (uc *TaskUseCases) UpdateTaskStatus(id string, input UpdateTaskStatusInput) (*domain.Task, error) {
	task, err := uc.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	task.Status = input.Status
	task.UpdatedAt = time.Now()

	if err := uc.repo.Update(task); err != nil {
		return nil, err
	}

	return task, nil
}

func (uc *TaskUseCases) DeleteTask(id string) error {
	return uc.repo.Delete(id)
}
