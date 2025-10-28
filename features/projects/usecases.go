package projects

import (
	"time"

	"github.com/google/uuid"
	"github.com/gprudencio/rate-limiter/shared/domain"
)

type CreateProjectInput struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	OwnerID     string `json:"owner_id" binding:"required"`
}

type UpdateProjectInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ProjectUseCases struct {
	repo ProjectRepository
}

func NewProjectUseCases(repo ProjectRepository) *ProjectUseCases {
	return &ProjectUseCases{repo: repo}
}

func (uc *ProjectUseCases) CreateProject(input CreateProjectInput) (*domain.Project, error) {
	now := time.Now()
	project := &domain.Project{
		ID:          uuid.New().String(),
		Name:        input.Name,
		Description: input.Description,
		OwnerID:     input.OwnerID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := uc.repo.Create(project); err != nil {
		return nil, err
	}

	return project, nil
}

func (uc *ProjectUseCases) GetProject(id string) (*domain.Project, error) {
	return uc.repo.GetByID(id)
}

func (uc *ProjectUseCases) ListProjects() ([]*domain.Project, error) {
	return uc.repo.List()
}

func (uc *ProjectUseCases) UpdateProject(id string, input UpdateProjectInput) (*domain.Project, error) {
	project, err := uc.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if input.Name != "" {
		project.Name = input.Name
	}
	if input.Description != "" {
		project.Description = input.Description
	}
	project.UpdatedAt = time.Now()

	if err := uc.repo.Update(project); err != nil {
		return nil, err
	}

	return project, nil
}

func (uc *ProjectUseCases) DeleteProject(id string) error {
	return uc.repo.Delete(id)
}
