package tasks

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type TasksController struct {
	useCases *TaskUseCases
}

func NewTasksController(useCases *TaskUseCases) *TasksController {
	return &TasksController{useCases: useCases}
}

func (ctrl *TasksController) Create(c *gin.Context) {
	var input CreateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := ctrl.useCases.CreateTask(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

func (ctrl *TasksController) Get(c *gin.Context) {
	id := c.Param("id")

	task, err := ctrl.useCases.GetTask(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func (ctrl *TasksController) List(c *gin.Context) {
	tasks, err := ctrl.useCases.ListTasks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func (ctrl *TasksController) Update(c *gin.Context) {
	id := c.Param("id")

	var input UpdateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := ctrl.useCases.UpdateTask(id, input)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func (ctrl *TasksController) UpdateStatus(c *gin.Context) {
	id := c.Param("id")

	var input UpdateTaskStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := ctrl.useCases.UpdateTaskStatus(id, input)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func (ctrl *TasksController) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := ctrl.useCases.DeleteTask(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
