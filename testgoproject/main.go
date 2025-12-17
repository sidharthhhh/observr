package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/observer/go-sdk/observer"
	"github.com/observer/go-sdk/observer/middleware"
)

func main() {
	// Create Observer client
	// Note: Ingestion URL is http://localhost:8080 because we are running outside Docker
	config := observer.DefaultConfig(
		"http://localhost:8080",
		"dev_api_key_insecure_change_in_production",
		"test-go-service",
		"development",
	)

	// Set OnError handler to see any SDK issues
	config.OnError = func(err error) {
		log.Printf("Observer SDK Error: %v", err)
	}

	client, err := observer.New(config)
	if err != nil {
		log.Fatalf("Failed to create observer client: %v", err)
	}
	defer client.Close()

	// Create handler
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		// Simulate some work
		time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"data": "some value"}`))
	})

	// Wrap with Observer middleware
	handler := middleware.NetHTTP(client)(mux)

	// Start load generator in background
	go func() {
		fmt.Println("Starting load generator...")
		// Wait a bit for server to start
		time.Sleep(2 * time.Second)

		client := &http.Client{}
		endpoints := []string{"http://localhost:8082/health", "http://localhost:8082/api/data"}

		for {
			url := endpoints[rand.Intn(len(endpoints))]
			resp, err := client.Get(url)
			if err != nil {
				log.Printf("Load gen error: %v", err)
				time.Sleep(1 * time.Second) // Wait bit longer on error
				continue
			}
			resp.Body.Close()

			// Sleep a bit to not overwhelm random ports
			time.Sleep(100 * time.Millisecond)
		}
		fmt.Println("Load generation complete.")
	}()

	fmt.Println("Starting test Go server on :8082...")
	if err := http.ListenAndServe(":8082", handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
