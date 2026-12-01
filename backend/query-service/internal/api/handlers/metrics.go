package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/query"
	"github.com/observer/backend/shared/models"
	"github.com/rs/zerolog/log"
)

// OverviewHandler handles GET /api/overview requests
type OverviewHandler struct {
	executor *query.Executor
}

// NewOverviewHandler creates a new overview handler
func NewOverviewHandler(executor *query.Executor) *OverviewHandler {
	return &OverviewHandler{
		executor: executor,
	}
}

// Handle processes overview requests
func (h *OverviewHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// Parse time range from query params
	timeRange, err := parseTimeRange(r)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "INVALID_TIME_RANGE", err.Error())
		return
	}

	// Get organization ID
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		writeErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid organization")
		return
	}

	// Get overview metrics
	metrics, err := h.executor.GetOverview(r.Context(), orgID, timeRange)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get overview metrics")
		writeErrorResponse(w, http.StatusInternalServerError, "QUERY_ERROR", "Failed to retrieve metrics")
		return
	}

	writeSuccessResponse(w, "Overview metrics retrieved", metrics)
}

// SeriesHandler handles GET /api/overview/series requests
type SeriesHandler struct {
	executor *query.Executor
}

// NewSeriesHandler creates a new series handler
func NewSeriesHandler(executor *query.Executor) *SeriesHandler {
	return &SeriesHandler{
		executor: executor,
	}
}

// Handle processes series requests
func (h *SeriesHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// Parse time range
	timeRange, err := parseTimeRange(r)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "INVALID_TIME_RANGE", err.Error())
		return
	}

	// Get organization ID
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		writeErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid organization")
		return
	}

	// Get series metrics
	series, err := h.executor.GetOverviewSeries(r.Context(), orgID, timeRange)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get overview series")
		writeErrorResponse(w, http.StatusInternalServerError, "QUERY_ERROR", "Failed to retrieve series")
		return
	}

	writeSuccessResponse(w, "Overview series retrieved", series)
}

// ServicesHandler handles GET /api/services requests
type ServicesHandler struct {
	executor *query.Executor
}

// NewServicesHandler creates a new services handler
func NewServicesHandler(executor *query.Executor) *ServicesHandler {
	return &ServicesHandler{
		executor: executor,
	}
}

// Handle processes services requests
func (h *ServicesHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// Parse time range
	timeRange, err := parseTimeRange(r)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "INVALID_TIME_RANGE", err.Error())
		return
	}

	// Get organization ID
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		writeErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid organization")
		return
	}

	// Get service metrics
	services, err := h.executor.GetServices(r.Context(), orgID, timeRange)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get service metrics")
		writeErrorResponse(w, http.StatusInternalServerError, "QUERY_ERROR", "Failed to retrieve services")
		return
	}

	writeSuccessResponse(w, "Service metrics retrieved", services)
}

// RoutesHandler handles GET /api/routes requests
type RoutesHandler struct {
	executor *query.Executor
}

// NewRoutesHandler creates a new routes handler
func NewRoutesHandler(executor *query.Executor) *RoutesHandler {
	return &RoutesHandler{
		executor: executor,
	}
}

// Handle processes routes requests
func (h *RoutesHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// Parse time range
	timeRange, err := parseTimeRange(r)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "INVALID_TIME_RANGE", err.Error())
		return
	}

	// Parse filters
	filters := query.RouteFilters{
		Service:     r.URL.Query().Get("service"),
		Environment: r.URL.Query().Get("environment"),
		Limit:       parseInt(r.URL.Query().Get("limit"), 100),
	}

	// Get organization ID
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		writeErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid organization")
		return
	}

	// Get route metrics
	routes, err := h.executor.GetRoutes(r.Context(), orgID, timeRange, filters)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get route metrics")
		writeErrorResponse(w, http.StatusInternalServerError, "QUERY_ERROR", "Failed to retrieve routes")
		return
	}

	writeSuccessResponse(w, "Route metrics retrieved", routes)
}

// SlowRoutesHandler handles GET /api/slow-routes requests
type SlowRoutesHandler struct {
	executor *query.Executor
}

// NewSlowRoutesHandler creates a new slow routes handler
func NewSlowRoutesHandler(executor *query.Executor) *SlowRoutesHandler {
	return &SlowRoutesHandler{
		executor: executor,
	}
}

// Handle processes slow routes requests
func (h *SlowRoutesHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// Parse time range
	timeRange, err := parseTimeRange(r)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "INVALID_TIME_RANGE", err.Error())
		return
	}

	// Parse limit
	limit := parseInt(r.URL.Query().Get("limit"), 20)

	// Get organization ID
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		writeErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid organization")
		return
	}

	// Get slow routes
	routes, err := h.executor.GetSlowRoutes(r.Context(), orgID, timeRange, limit)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get slow routes")
		writeErrorResponse(w, http.StatusInternalServerError, "QUERY_ERROR", "Failed to retrieve slow routes")
		return
	}

	writeSuccessResponse(w, "Slow routes retrieved", routes)
}

// parseTimeRange parses time range from query parameters
// Supports: start, end (Unix timestamps in seconds)
// Default: last 1 hour
func parseTimeRange(r *http.Request) (query.TimeRange, error) {
	now := time.Now()

	// Default to last 1 hour
	start := now.Add(-1 * time.Hour)
	end := now

	// Parse start time
	if startStr := r.URL.Query().Get("start"); startStr != "" {
		startUnix, err := strconv.ParseInt(startStr, 10, 64)
		if err == nil {
			start = time.Unix(startUnix, 0)
		}
	}

	// Parse end time
	if endStr := r.URL.Query().Get("end"); endStr != "" {
		endUnix, err := strconv.ParseInt(endStr, 10, 64)
		if err == nil {
			end = time.Unix(endUnix, 0)
		}
	}

	return query.TimeRange{
		Start: start,
		End:   end,
	}, nil
}

// parseInt parses integer with default value
func parseInt(s string, defaultValue int) int {
	if s == "" {
		return defaultValue
	}
	val, err := strconv.Atoi(s)
	if err != nil {
		return defaultValue
	}
	return val
}

// writeSuccessResponse writes a JSON success response
func writeSuccessResponse(w http.ResponseWriter, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := models.NewSuccessResponse(message, data)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error().Err(err).Msg("Failed to encode success response")
	}
}

// writeErrorResponse writes a JSON error response
func writeErrorResponse(w http.ResponseWriter, statusCode int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := models.NewErrorResponse(code, message, "")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error().Err(err).Msg("Failed to encode error response")
	}
}
