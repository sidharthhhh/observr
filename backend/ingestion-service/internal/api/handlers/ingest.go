package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/observer/backend/ingestion-service/internal/queue"
	"github.com/observer/backend/shared/models"
	"github.com/observer/backend/shared/telemetry"
	"github.com/rs/zerolog/log"
)

// IngestHandler handles metric ingestion requests
type IngestHandler struct {
	producer  queue.Producer
	validator *telemetry.Validator
	sanitizer *telemetry.Sanitizer
}

// NewIngestHandler creates a new ingest handler
func NewIngestHandler(producer queue.Producer) *IngestHandler {
	return &IngestHandler{
		producer:  producer,
		validator: telemetry.NewValidator(),
		sanitizer: telemetry.NewSanitizer(),
	}
}

// Handle processes POST /api/v1/ingest requests
// Accepts metric events from agents and enqueues them to Redis
func (h *IngestHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		writeErrorResponse(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only POST method is allowed")
		return
	}

	// Parse request body
	var event models.MetricEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		log.Warn().Err(err).Msg("Failed to decode request body")
		writeErrorResponse(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON payload")
		return
	}

	// Validate event
	if err := h.validateEvent(&event); err != nil {
		log.Warn().Err(err).Msg("Event validation failed")
		writeErrorResponse(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	// Sanitize event
	h.sanitizeEvent(&event)

	// Set Organization ID from context
	if orgID, ok := r.Context().Value("organization_id").(int); ok {
		event.OrganizationID = orgID
	} else {
		log.Error().Msg("Organization ID not found in context")
		writeErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal Server Error")
		return
	}

	// Enqueue to Redis Stream
	if err := h.producer.Push(r.Context(), &event); err != nil {
		log.Error().Err(err).Msg("Failed to enqueue event")

		// Return 503 Service Unavailable if queue is down
		// This tells the agent to retry
		writeErrorResponse(w, http.StatusServiceUnavailable, "QUEUE_ERROR", "Failed to enqueue event")
		return
	}

	// Log successful ingestion
	log.Debug().
		Str("service", event.Service).
		Str("environment", event.Environment).
		Str("route", event.HTTP.Route).
		Msg("Event ingested successfully")

	// Return 202 Accepted
	writeSuccessResponse(w, http.StatusAccepted, "Event accepted", map[string]int{
		"accepted": 1,
	})
}

// validateEvent validates the metric event
func (h *IngestHandler) validateEvent(event *models.MetricEvent) error {
	// Validate service name
	if err := h.validator.ValidateServiceName(event.Service); err != nil {
		return err
	}

	// Validate environment
	if err := h.validator.ValidateEnvironment(event.Environment); err != nil {
		return err
	}

	// Validate HTTP method
	if err := h.validator.ValidateHTTPMethod(event.HTTP.Method); err != nil {
		return err
	}

	// Validate route
	if err := h.validator.ValidateRoute(event.HTTP.Route); err != nil {
		return err
	}

	// Validate status code
	if err := h.validator.ValidateStatusCode(event.HTTP.StatusCode); err != nil {
		return err
	}

	// Validate latency
	if err := h.validator.ValidateLatency(event.LatencyMs); err != nil {
		return err
	}

	// Run model-level validation
	return event.Validate()
}

// sanitizeEvent sanitizes sensitive data from event
func (h *IngestHandler) sanitizeEvent(event *models.MetricEvent) {
	// Sanitize route
	event.HTTP.Route = h.sanitizer.SanitizeRoute(event.HTTP.Route)

	// Sanitize error class
	if event.Error.ErrorClass != "" {
		event.Error.ErrorClass = h.sanitizer.SanitizeErrorClass(event.Error.ErrorClass)
	}
}

// writeSuccessResponse writes a JSON success response
func writeSuccessResponse(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := models.NewSuccessResponse(message, data)
	json.NewEncoder(w).Encode(response)
}

// writeErrorResponse writes a JSON error response
func writeErrorResponse(w http.ResponseWriter, statusCode int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := models.NewErrorResponse(code, message, "")
	json.NewEncoder(w).Encode(response)
}
