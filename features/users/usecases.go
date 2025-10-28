package users

import (
	"time"

	"github.com/google/uuid"
	"github.com/gprudencio/rate-limiter/shared/domain"
)

type CreateUserInput struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

type UpdateUserInput struct {
	Name  string `json:"name"`
	Email string `json:"email" binding:"omitempty,email"`
}

type UserUseCases struct {
	repo UserRepository
}

func NewUserUseCases(repo UserRepository) *UserUseCases {
	return &UserUseCases{repo: repo}
}

func (uc *UserUseCases) CreateUser(input CreateUserInput) (*domain.User, error) {
	now := time.Now()
	user := &domain.User{
		ID:        uuid.New().String(),
		Name:      input.Name,
		Email:     input.Email,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := uc.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (uc *UserUseCases) GetUser(id string) (*domain.User, error) {
	return uc.repo.GetByID(id)
}

func (uc *UserUseCases) ListUsers() ([]*domain.User, error) {
	return uc.repo.List()
}

func (uc *UserUseCases) UpdateUser(id string, input UpdateUserInput) (*domain.User, error) {
	user, err := uc.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if input.Name != "" {
		user.Name = input.Name
	}
	if input.Email != "" {
		user.Email = input.Email
	}
	user.UpdatedAt = time.Now()

	if err := uc.repo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (uc *UserUseCases) DeleteUser(id string) error {
	return uc.repo.Delete(id)
}
