package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/ohadhageoffrey/proximi-backend/database"
	"github.com/ohadhageoffrey/proximi-backend/models"
)

func main() {

	// Initialize Database
	db := database.ConnectDB()

	// Auto migrate models
	err := db.AutoMigrate(
		&models.User{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Initialize Gin router
	router := gin.Default()

	// Health check route
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Proximi Backend Running 🚀",
		})
	})

	// Get port from env or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port", port)

	// Start server
	err = router.Run(":" + port)
	if err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
