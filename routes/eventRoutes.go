package routes

import (
	"eventmanager-backend/controllers"
	"eventmanager-backend/middleware"

	"github.com/gin-gonic/gin"
)

func EventRoutes(router *gin.RouterGroup) {
	router.GET("", controllers.GetEvents)
	router.POST("", middleware.Protect(), controllers.CreateEvent)
	router.GET("/:id", controllers.GetEventById)
}
