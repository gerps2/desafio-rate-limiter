package tasks

import "github.com/gin-gonic/gin"

func RegisterTaskRoutes(router *gin.RouterGroup, controller *TasksController) {
	tasks := router.Group("/tasks")
	{
		tasks.POST("", controller.Create)
		tasks.GET("", controller.List)
		tasks.GET("/:id", controller.Get)
		tasks.PUT("/:id", controller.Update)
		tasks.PATCH("/:id/status", controller.UpdateStatus)
		tasks.DELETE("/:id", controller.Delete)
	}
}
