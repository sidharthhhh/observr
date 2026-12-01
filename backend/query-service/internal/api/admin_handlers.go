package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/authstore"
	"github.com/observer/backend/query-service/internal/models"
	"github.com/rs/zerolog/log"
)

// AdminHandler handles admin endpoints
type AdminHandler struct {
	store *authstore.Store
}

// NewAdminHandler creates a new admin handler
func NewAdminHandler(store *authstore.Store) *AdminHandler {
	return &AdminHandler{store: store}
}

// ListUsers lists all users in the organization
func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	users, err := h.store.ListUsers(claims.OrganizationID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to list users")
		http.Error(w, "Failed to list users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// CreateUser creates a new user in the organization
func (h *AdminHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
		RoleName string `json:"role_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		http.Error(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	// Hash password
	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		log.Error().Err(err).Msg("Failed to hash password")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Create user
	user := &models.User{
		OrganizationID: claims.OrganizationID,
		Email:          req.Email,
		PasswordHash:   passwordHash,
		FullName:       req.FullName,
		IsActive:       true,
	}

	if err := h.store.CreateUser(user); err != nil {
		log.Error().Err(err).Msg("Failed to create user")
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	// Assign role
	if req.RoleName != "" {
		role, err := h.store.GetRoleByName(req.RoleName)
		if err != nil {
			log.Error().Err(err).Str("role", req.RoleName).Msg("Failed to get role")
		} else {
			if err := h.store.AssignRoleToUser(user.ID, role.ID); err != nil {
				log.Error().Err(err).Msg("Failed to assign role")
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

// DeleteUser deletes a user
func (h *AdminHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Get user to check organization
	user, err := h.store.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Check if user belongs to the same organization
	if user.OrganizationID != claims.OrganizationID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Prevent self-deletion
	if user.ID == claims.UserID {
		http.Error(w, "Cannot delete your own account", http.StatusBadRequest)
		return
	}

	// Deactivate the user in PostgreSQL
	user.IsActive = false
	if err := h.store.UpdateUser(user); err != nil {
		log.Error().Err(err).Int("user_id", user.ID).Msg("Failed to deactivate user")
		http.Error(w, "Failed to deactivate user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}

// GetOrganization returns the current organization details
func (h *AdminHandler) GetOrganization(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	org, err := h.store.GetOrganizationByID(claims.OrganizationID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get organization")
		http.Error(w, "Failed to get organization", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(org)
}

// UpdateOrganization updates organization details
func (h *AdminHandler) UpdateOrganization(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.UpdateOrganizationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Update only fields that are provided
	org := &models.Organization{
		ID: claims.OrganizationID,
	}

	// Get existing organization first
	existingOrg, err := h.store.GetOrganizationByID(claims.OrganizationID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get organization")
		http.Error(w, "Failed to get organization", http.StatusInternalServerError)
		return
	}

	// Copy existing values
	org.Name = existingOrg.Name
	org.Tier = existingOrg.Tier
	org.APIKey = existingOrg.APIKey
	org.Status = existingOrg.Status
	org.MaxUsers = existingOrg.MaxUsers
	org.CreatedBy = existingOrg.CreatedBy

	// Update only provided fields
	if req.Name != nil {
		org.Name = *req.Name
	} else {
		org.Name = existingOrg.Name
	}
	if req.LogoURL != nil {
		org.LogoURL = req.LogoURL
	} else {
		org.LogoURL = existingOrg.LogoURL
	}
	if req.BrandColor != nil {
		org.BrandColor = req.BrandColor
	} else {
		org.BrandColor = existingOrg.BrandColor
	}
	if req.Website != nil {
		org.Website = req.Website
	} else {
		org.Website = existingOrg.Website
	}
	if req.Description != nil {
		org.Description = req.Description
	} else {
		org.Description = existingOrg.Description
	}

	if err := h.store.UpdateOrganization(org); err != nil {
		log.Error().Err(err).Msg("Failed to update organization")
		http.Error(w, "Failed to update organization", http.StatusInternalServerError)
		return
	}

	// Fetch updated organization to return
	updatedOrg, err := h.store.GetOrganizationByID(claims.OrganizationID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get updated organization")
		http.Error(w, "Organization updated but failed to fetch details", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedOrg)
}

// RegenerateAPIKey generates a new API key for the organization
func (h *AdminHandler) RegenerateAPIKey(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Generate new key
	newKey, err := auth.GenerateAPIKey()
	if err != nil {
		log.Error().Err(err).Msg("Failed to generate API key")
		http.Error(w, "Failed to generate API key", http.StatusInternalServerError)
		return
	}

	// Update in DB
	if err := h.store.UpdateAPIKey(claims.OrganizationID, newKey); err != nil {
		log.Error().Err(err).Msg("Failed to update API key")
		http.Error(w, "Failed to update API key", http.StatusInternalServerError)
		return
	}

	// Return new key
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"api_key": newKey})
}
