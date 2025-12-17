package main

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	"github.com/observer/go-sdk/observer"
	"github.com/observer/go-sdk/observer/middleware"
)

func main() {
	// Create Observer client
	config := observer.DefaultConfig(
		"http://localhost:8080",
		"dev_api_key_insecure_change_in_production",
		"echo-example-service",
		"development",
	)

	client, err := observer.New(config)
	if err != nil {
		log.Fatalf("Failed to create observer client: %v", err)
	}
	defer client.Close()

	// Create Echo instance
	e := echo.New()

	// Middleware
	e.Use(echomiddleware.Logger())
	e.Use(echomiddleware.Recover())

	// Add Observer middleware
	e.Use(middleware.Echo(client))

	// Routes
	e.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Hello from Echo with Observer!",
		})
	})

	e.GET("/users/:id", func(c echo.Context) error {
		id := c.Param("id")
		return c.JSON(http.StatusOK, map[string]string{
			"user_id": id,
		})
	})

	e.GET("/error", func(c echo.Context) error {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Something went wrong",
		})
	})

	e.POST("/users", func(c echo.Context) error {
		return c.JSON(http.StatusCreated, map[string]string{
			"message": "User created",
		})
	})

	// Start server
	log.Println("Starting Echo server on :3002")
	log.Println("Try: http://localhost:3002")
	log.Println("Try: http://localhost:3002/users/123")

	if err := e.Start(":3002"); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
