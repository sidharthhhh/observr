package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/observer/backend/shared/models"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	serviceName    string
	serviceVersion string
	checkDB        func() bool
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(serviceName, serviceVersion string, checkDB func() bool) *HealthHandler {
	return &HealthHandler{
		serviceName:    serviceName,
		serviceVersion: serviceVersion,
		checkDB:        checkDB,
	}
}

// Handle processes GET /health requests
func (h *HealthHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// Check ClickHouse connectivity
	dbHealthy := h.checkDB()

	status := "healthy"
	statusCode := http.StatusOK

	if !dbHealthy {
		status = "unhealthy"
		statusCode = http.StatusServiceUnavailable
	}

	// Build response
	response := models.HealthResponse{
		Status:  status,
		Service: h.serviceName,
		Version: h.serviceVersion,
		Dependencies: map[string]string{
			"clickhouse": func() string {
				if dbHealthy {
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
