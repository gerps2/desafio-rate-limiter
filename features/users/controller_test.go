package users

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestRouter() (*gin.Engine, *UsersController) {
	gin.SetMode(gin.TestMode)

	repo := NewInMemoryUserRepository()
	useCases := NewUserUseCases(repo)
	controller := NewUsersController(useCases)

	router := gin.New()
	api := router.Group("/api/v1")
	RegisterUserRoutes(api, controller)

	return router, controller
}

func TestController_Create(t *testing.T) {
	router, _ := setupTestRouter()

	input := CreateUserInput{
		Name:  "John Doe",
		Email: "john@example.com",
	}
	body, _ := json.Marshal(input)

	req := httptest.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestController_List(t *testing.T) {
	router, _ := setupTestRouter()

	req := httptest.NewRequest("GET", "/api/v1/users", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestController_Get_NotFound(t *testing.T) {
	router, _ := setupTestRouter()

	req := httptest.NewRequest("GET", "/api/v1/users/non-existent", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
