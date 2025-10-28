package users

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateUser(t *testing.T) {
	repo := NewInMemoryUserRepository()
	useCases := NewUserUseCases(repo)

	input := CreateUserInput{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	user, err := useCases.CreateUser(input)
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.NotEmpty(t, user.ID)
	assert.Equal(t, "John Doe", user.Name)
	assert.Equal(t, "john@example.com", user.Email)
}

func TestGetUser(t *testing.T) {
	repo := NewInMemoryUserRepository()
	useCases := NewUserUseCases(repo)

	input := CreateUserInput{Name: "John Doe", Email: "john@example.com"}
	created, _ := useCases.CreateUser(input)

	user, err := useCases.GetUser(created.ID)
	assert.NoError(t, err)
	assert.Equal(t, created.ID, user.ID)
	assert.Equal(t, "John Doe", user.Name)
}

func TestGetUser_NotFound(t *testing.T) {
	repo := NewInMemoryUserRepository()
	useCases := NewUserUseCases(repo)

	user, err := useCases.GetUser("non-existent")
	assert.Error(t, err)
	assert.Nil(t, user)
}

func TestListUsers(t *testing.T) {
	repo := NewInMemoryUserRepository()
	useCases := NewUserUseCases(repo)

	input1 := CreateUserInput{Name: "User 1", Email: "user1@example.com"}
	input2 := CreateUserInput{Name: "User 2", Email: "user2@example.com"}

	_, _ = useCases.CreateUser(input1)
	_, _ = useCases.CreateUser(input2)

	users, err := useCases.ListUsers()
	assert.NoError(t, err)
	assert.Len(t, users, 2)
}

func TestUpdateUser(t *testing.T) {
	repo := NewInMemoryUserRepository()
	useCases := NewUserUseCases(repo)

	input := CreateUserInput{Name: "John Doe", Email: "john@example.com"}
	created, _ := useCases.CreateUser(input)

	updateInput := UpdateUserInput{Name: "Jane Doe"}
	updated, err := useCases.UpdateUser(created.ID, updateInput)

	assert.NoError(t, err)
	assert.Equal(t, "Jane Doe", updated.Name)
	assert.Equal(t, "john@example.com", updated.Email)
}

func TestDeleteUser(t *testing.T) {
	repo := NewInMemoryUserRepository()
	useCases := NewUserUseCases(repo)

	input := CreateUserInput{Name: "John Doe", Email: "john@example.com"}
	created, _ := useCases.CreateUser(input)

	err := useCases.DeleteUser(created.ID)
	assert.NoError(t, err)

	user, err := useCases.GetUser(created.ID)
	assert.Error(t, err)
	assert.Nil(t, user)
}
