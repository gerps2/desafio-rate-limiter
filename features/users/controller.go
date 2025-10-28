package users

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type UsersController struct {
	useCases *UserUseCases
}

func NewUsersController(useCases *UserUseCases) *UsersController {
	return &UsersController{useCases: useCases}
}

func (ctrl *UsersController) Create(c *gin.Context) {
	var input CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := ctrl.useCases.CreateUser(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (ctrl *UsersController) Get(c *gin.Context) {
	id := c.Param("id")

	user, err := ctrl.useCases.GetUser(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (ctrl *UsersController) List(c *gin.Context) {
	users, err := ctrl.useCases.ListUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}

func (ctrl *UsersController) Update(c *gin.Context) {
	id := c.Param("id")

	var input UpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := ctrl.useCases.UpdateUser(id, input)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (ctrl *UsersController) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := ctrl.useCases.DeleteUser(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
