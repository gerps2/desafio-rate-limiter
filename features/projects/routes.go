package projects

import "github.com/gin-gonic/gin"

func RegisterProjectRoutes(router *gin.RouterGroup, controller *ProjectsController) {
	projects := router.Group("/projects")
	{
		projects.POST("", controller.Create)
		projects.GET("", controller.List)
		projects.GET("/:id", controller.Get)
		projects.PUT("/:id", controller.Update)
		projects.DELETE("/:id", controller.Delete)
	}
}
