package routes

import (
	"eventmanager-backend/controllers"
	"eventmanager-backend/middleware"

	"github.com/gin-gonic/gin"
)

func OrderRoutes(router *gin.RouterGroup) {
	router.POST("", middleware.Protect(), controllers.CreateOrder)
	router.GET("/:id", middleware.Protect(), controllers.GetOrderById)
}
