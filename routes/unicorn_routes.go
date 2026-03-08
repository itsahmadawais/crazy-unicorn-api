package routes

import (
	"unicorn-api/controllers"

	"github.com/gin-gonic/gin"
)

func UnicornRoutes(router *gin.Engine) {
	u := router.Group("/unicorns")
	{
		u.POST("", controllers.CreateUnicorn)
		u.GET("", controllers.GetAllUnicorns)
		u.GET("/:id", controllers.GetUnicorn)
		u.PUT("/:id", controllers.UpdateUnicorn)
		u.DELETE("/:id", controllers.DeleteUnicorn)
	}
}