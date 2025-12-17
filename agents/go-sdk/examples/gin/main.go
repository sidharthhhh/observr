package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/observer/go-sdk/observer"
	"github.com/observer/go-sdk/observer/middleware"
)

func main() {
	// Create Observer client
	config := observer.DefaultConfig(
		"http://localhost:8080",
		"dev_api_key_insecure_change_in_production",
		"gin-example-service",
		"development",
	)

	client, err := observer.New(config)
	if err != nil {
		log.Fatalf("Failed to create observer client: %v", err)
	}
	defer client.Close()

	// Create Gin router
	r := gin.Default()

	// Add Observer middleware
	r.Use(middleware.Gin(client))

	// Define routes
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello from Gin with Observer!",
		})
	})

	r.GET("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, gin.H{
			"user_id": id,
		})
	})

	r.GET("/error", func(c *gin.Context) {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Something went wrong",
		})
	})

	r.POST("/users", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{
			"message": "User created",
		})
	})

	// Start server
	log.Println("Starting Gin server on :3001")
	log.Println("Try: http://localhost:3001")
	log.Println("Try: http://localhost:3001/users/123")

	if err := r.Run(":3001"); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
