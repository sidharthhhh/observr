package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/observer/go-sdk/observer"
	"github.com/observer/go-sdk/observer/middleware"
)

func main() {
	// Create Observer client
	config := observer.DefaultConfig(
		"http://localhost:8080",                     // Ingestion URL
		"dev_api_key_insecure_change_in_production", // API key
		"example-service",                           // Service name
		"development",                               // Environment
	)

	// Optional: Add error callback
	config.OnError = func(err error) {
		log.Printf("Observer error: %v", err)
	}

	client, err := observer.New(config)
	if err != nil {
		log.Fatalf("Failed to create observer client: %v", err)
	}
	defer client.Close()

	// Create HTTP mux
	mux := http.NewServeMux()

	// Define handlers
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Hello, Observer!")
	})

	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "User endpoint")
	})

	mux.HandleFunc("/error", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "Error endpoint")
	})

	// Wrap with Observer middleware
	handler := middleware.NetHTTP(client)(mux)

	// Start server
	log.Println("Starting server on :3000")
	log.Println("Try: http://localhost:3000")
	log.Println("Try: http://localhost:3000/users/123")
	log.Println("Try: http://localhost:3000/error")

	if err := http.ListenAndServe(":3000", handler); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
