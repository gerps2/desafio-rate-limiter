package projects

import (
	"fmt"
	"sync"

	"github.com/gprudencio/rate-limiter/shared/domain"
)

type ProjectRepository interface {
	Create(project *domain.Project) error
	GetByID(id string) (*domain.Project, error)
	List() ([]*domain.Project, error)
	Update(project *domain.Project) error
	Delete(id string) error
}

type InMemoryProjectRepository struct {
	projects map[string]*domain.Project
	mu       sync.RWMutex
}

func NewInMemoryProjectRepository() *InMemoryProjectRepository {
	return &InMemoryProjectRepository{
		projects: make(map[string]*domain.Project),
	}
}

func (r *InMemoryProjectRepository) Create(project *domain.Project) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.projects[project.ID]; exists {
		return fmt.Errorf("project with ID %s already exists", project.ID)
	}

	r.projects[project.ID] = project
	return nil
}

func (r *InMemoryProjectRepository) GetByID(id string) (*domain.Project, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	project, exists := r.projects[id]
	if !exists {
		return nil, fmt.Errorf("project with ID %s not found", id)
	}

	return project, nil
}

func (r *InMemoryProjectRepository) List() ([]*domain.Project, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	projects := make([]*domain.Project, 0, len(r.projects))
	for _, project := range r.projects {
		projects = append(projects, project)
	}

	return projects, nil
}

func (r *InMemoryProjectRepository) Update(project *domain.Project) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.projects[project.ID]; !exists {
		return fmt.Errorf("project with ID %s not found", project.ID)
	}

	r.projects[project.ID] = project
	return nil
}

func (r *InMemoryProjectRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.projects[id]; !exists {
		return fmt.Errorf("project with ID %s not found", id)
	}

	delete(r.projects, id)
	return nil
}
