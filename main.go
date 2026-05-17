package main

import (
	"log"
	"os"

	"eventmanager-backend/config"
	"eventmanager-backend/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	config.ConnectDB()

	r := gin.Default()
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(corsConfig))

	r.GET("/", func(c *gin.Context) {
		c.String(200, "API is running...")
	})

	api := r.Group("/api")
	{
		routes.AuthRoutes(api.Group("/auth"))
		routes.EventRoutes(api.Group("/events"))
		routes.OrderRoutes(api.Group("/orders"))
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "5002"
	}

	log.Printf("Server running on port %s", port)
	r.Run(":" + port)
}
