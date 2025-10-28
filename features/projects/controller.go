package projects

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProjectsController struct {
	useCases *ProjectUseCases
}

func NewProjectsController(useCases *ProjectUseCases) *ProjectsController {
	return &ProjectsController{useCases: useCases}
}

func (ctrl *ProjectsController) Create(c *gin.Context) {
	var input CreateProjectInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project, err := ctrl.useCases.CreateProject(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, project)
}

func (ctrl *ProjectsController) Get(c *gin.Context) {
	id := c.Param("id")

	project, err := ctrl.useCases.GetProject(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	c.JSON(http.StatusOK, project)
}

func (ctrl *ProjectsController) List(c *gin.Context) {
	projects, err := ctrl.useCases.ListProjects()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, projects)
}

func (ctrl *ProjectsController) Update(c *gin.Context) {
	id := c.Param("id")

	var input UpdateProjectInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project, err := ctrl.useCases.UpdateProject(id, input)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	c.JSON(http.StatusOK, project)
}

func (ctrl *ProjectsController) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := ctrl.useCases.DeleteProject(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
