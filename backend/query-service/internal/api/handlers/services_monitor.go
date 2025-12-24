package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/query"
	"github.com/rs/zerolog/log"
)

// ServicesMonitorHandler handles active services monitoring requests
type ServicesMonitorHandler struct {
	executor *query.Executor
}

// NewServicesMonitorHandler creates a new services monitor handler
func NewServicesMonitorHandler(executor *query.Executor) *ServicesMonitorHandler {
	return &ServicesMonitorHandler{
		executor: executor,
	}
}

// HandleStatus returns the active/inactive status of all services
func (h *ServicesMonitorHandler) HandleStatus(w http.ResponseWriter, r *http.Request) {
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

	statuses, err := h.executor.GetServicesStatus(r.Context(), orgID, timeRange)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get services status")
		writeErrorResponse(w, http.StatusInternalServerError, "QUERY_ERROR", "Failed to retrieve services status")
		return
	}

	writeSuccessResponse(w, "Services status retrieved", statuses)
}

// HandleDetails returns detailed metrics for a specific service
func (h *ServicesMonitorHandler) HandleDetails(w http.ResponseWriter, r *http.Request) {
	serviceName := chi.URLParam(r, "name")
	if serviceName == "" {
		writeErrorResponse(w, http.StatusBadRequest, "MISSING_PARAM", "Service name is required")
		return
	}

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

	details, err := h.executor.GetServiceDetail(r.Context(), orgID, serviceName, timeRange)
	if err != nil {
		log.Error().Err(err).Str("service", serviceName).Msg("Failed to get service details")
		writeErrorResponse(w, http.StatusInternalServerError, "QUERY_ERROR", "Failed to retrieve service details")
		return
	}

	writeSuccessResponse(w, "Service details retrieved", details)
}
