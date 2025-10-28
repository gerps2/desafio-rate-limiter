package users

import "github.com/gin-gonic/gin"

func RegisterUserRoutes(router *gin.RouterGroup, controller *UsersController) {
	users := router.Group("/users")
	{
		users.POST("", controller.Create)
		users.GET("", controller.List)
		users.GET("/:id", controller.Get)
		users.PUT("/:id", controller.Update)
		users.DELETE("/:id", controller.Delete)
	}
}
