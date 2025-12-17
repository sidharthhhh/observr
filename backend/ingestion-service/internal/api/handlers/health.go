package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/observer/backend/shared/models"
	"github.com/rs/zerolog/log"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	serviceName    string
	serviceVersion string
	checkRedis     func() bool // Function to check Redis connectivity
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(serviceName, serviceVersion string, checkRedis func() bool) *HealthHandler {
	return &HealthHandler{
		serviceName:    serviceName,
		serviceVersion: serviceVersion,
		checkRedis:     checkRedis,
	}
}

// Handle processes GET /health requests
func (h *HealthHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// Check Redis connectivity
	redisHealthy := h.checkRedis()

	status := "healthy"
	statusCode := http.StatusOK

	if !redisHealthy {
		status = "unhealthy"
		statusCode = http.StatusServiceUnavailable
		log.Warn().Msg("Health check failed: Redis unavailable")
	}

	// Build response
	response := models.HealthResponse{
		Status:  status,
		Service: h.serviceName,
		Version: h.serviceVersion,
		Dependencies: map[string]string{
			"redis": func() string {
				if redisHealthy {
					return "healthy"
				}
				return "unhealthy"
			}(),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}
