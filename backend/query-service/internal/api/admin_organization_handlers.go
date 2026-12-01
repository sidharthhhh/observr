package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/observer/backend/query-service/internal/admin"
	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/models"
	"github.com/rs/zerolog/log"
)

// AdminOrganizationHandler handles admin organization management
type AdminOrganizationHandler struct {
	adminStore *admin.Store
}

// NewAdminOrganizationHandler creates a new admin organization handler
func NewAdminOrganizationHandler(adminStore *admin.Store) *AdminOrganizationHandler {
	return &AdminOrganizationHandler{adminStore: adminStore}
}

// ListOrganizations lists all organizations
func (h *AdminOrganizationHandler) ListOrganizations(w http.ResponseWriter, r *http.Request) {
	orgs, err := h.adminStore.ListAllOrganizations()
	if err != nil {
		log.Error().Err(err).Msg("Failed to list organizations")
		http.Error(w, "Failed to list organizations", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orgs)
}

// CreateOrganization creates a new organization
func (h *AdminOrganizationHandler) CreateOrganization(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.AdminOrganizationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate
	if req.Name == "" {
		http.Error(w, "Organization name is required", http.StatusBadRequest)
		return
	}
	if req.Tier == "" {
		req.Tier = "basic"
	}
	if req.MaxUsers == 0 {
		req.MaxUsers = 50
	}

	// Generate API key
	apiKey, err := auth.GenerateAPIKey()
	if err != nil {
		log.Error().Err(err).Msg("Failed to generate API key")
		http.Error(w, "Failed to generate API key", http.StatusInternalServerError)
		return
	}

	// Helper function to convert string to *string
	strPtr := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}

	org := &models.Organization{
		Name:        req.Name,
		Tier:        req.Tier,
		APIKey:      apiKey,
		LogoURL:     strPtr(req.LogoURL),
		BrandColor:  strPtr(req.BrandColor),
		Website:     strPtr(req.Website),
		Description: strPtr(req.Description),
		MaxUsers:    req.MaxUsers,
		Status:      "active",
	}

	if err := h.adminStore.CreateOrganizationAsAdmin(org, claims.UserID); err != nil {
		log.Error().Err(err).Msg("Failed to create organization")
		http.Error(w, "Failed to create organization", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(org)
}

// GetOrganization gets organization details with stats
func (h *AdminOrganizationHandler) GetOrganization(w http.ResponseWriter, r *http.Request) {
	orgIDStr := chi.URLParam(r, "id")
	orgID, err := strconv.Atoi(orgIDStr)
	if err != nil {
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	orgs, err := h.adminStore.ListAllOrganizations()
	if err != nil {
		log.Error().Err(err).Msg("Failed to get organization")
		http.Error(w, "Failed to get organization", http.StatusInternalServerError)
		return
	}

	for _, org := range orgs {
		if org.ID == orgID {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(org)
			return
		}
	}

	http.Error(w, "Organization not found", http.StatusNotFound)
}

// UpdateOrganizationStatus updates organization status
func (h *AdminOrganizationHandler) UpdateOrganizationStatus(w http.ResponseWriter, r *http.Request) {
	orgIDStr := chi.URLParam(r, "id")
	orgID, err := strconv.Atoi(orgIDStr)
	if err != nil {
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate status
	validStatuses := map[string]bool{"active": true, "suspended": true, "deleted": true}
	if !validStatuses[req.Status] {
		http.Error(w, "Invalid status. Must be: active, suspended, or deleted", http.StatusBadRequest)
		return
	}

	if err := h.adminStore.UpdateOrganizationStatus(orgID, req.Status); err != nil {
		log.Error().Err(err).Msg("Failed to update organization status")
		http.Error(w, "Failed to update organization status", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

// DeleteOrganization permanently deletes an organization
func (h *AdminOrganizationHandler) DeleteOrganization(w http.ResponseWriter, r *http.Request) {
	orgIDStr := chi.URLParam(r, "id")
	orgID, err := strconv.Atoi(orgIDStr)
	if err != nil {
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	if err := h.adminStore.DeleteOrganization(orgID); err != nil {
		log.Error().Err(err).Msg("Failed to delete organization")
		http.Error(w, "Failed to delete organization", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetOrganizationResources gets resource usage for an organization
func (h *AdminOrganizationHandler) GetOrganizationResources(w http.ResponseWriter, r *http.Request) {
	orgIDStr := chi.URLParam(r, "id")
	orgID, err := strconv.Atoi(orgIDStr)
	if err != nil {
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	resources, err := h.adminStore.GetOrganizationResources(orgID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get organization resources")
		http.Error(w, "Failed to get organization resources", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resources)
}

// GetOrganizationFeatures gets features for an organization
func (h *AdminOrganizationHandler) GetOrganizationFeatures(w http.ResponseWriter, r *http.Request) {
	orgIDStr := chi.URLParam(r, "id")
	orgID, err := strconv.Atoi(orgIDStr)
	if err != nil {
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	features, err := h.adminStore.GetOrganizationFeatures(orgID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get organization features")
		http.Error(w, "Failed to get organization features", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(features)
}

// ToggleOrganizationFeature enables/disables a feature for an organization
func (h *AdminOrganizationHandler) ToggleOrganizationFeature(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	orgIDStr := chi.URLParam(r, "id")
	orgID, err := strconv.Atoi(orgIDStr)
	if err != nil {
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	var req models.FeatureToggleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.adminStore.ToggleOrganizationFeature(orgID, req.FeatureName, req.Enabled, claims.UserID); err != nil {
		log.Error().Err(err).Msg("Failed to toggle feature")
		http.Error(w, "Failed to toggle feature", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

// UpdateOrganization updates organization details (admin only)
func (h *AdminOrganizationHandler) UpdateOrganization(w http.ResponseWriter, r *http.Request) {
	orgIDStr := chi.URLParam(r, "id")
	orgID, err := strconv.Atoi(orgIDStr)
	if err != nil {
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	var req models.AdminOrganizationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Helper function to convert string to *string
	strPtr := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}

	org := &models.Organization{
		ID:          orgID,
		Name:        req.Name,
		Tier:        req.Tier,
		MaxUsers:    req.MaxUsers,
		Website:     strPtr(req.Website),
		Description: strPtr(req.Description),
	}

	if err := h.adminStore.UpdateOrganizationDetails(org); err != nil {
		log.Error().Err(err).Msg("Failed to update organization details")
		http.Error(w, "Failed to update organization details", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}
