package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Loading configuration (coming from config.go)
	LoadConfig()

	// Gin engine build
	r := gin.Default()

	// Define routes
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "Server is up and running!"})
	})

	// webhook route (coming from handler.go)
	r.POST("/webhook", HandleWebhook)

	// Running the server
	log.Printf("Server is running on port %s...", Port)
	r.Run(":" + Port)
}
