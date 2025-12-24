package api

import (
	"encoding/json"
	"net/http"

	"github.com/observer/backend/query-service/internal/admin"
	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/authstore"
	"github.com/rs/zerolog/log"
)

// ProfileHandler handles profile management endpoints
type ProfileHandler struct {
	store      *authstore.Store
	adminStore *admin.Store
}

// NewProfileHandler creates a new profile handler
func NewProfileHandler(store *authstore.Store, adminStore *admin.Store) *ProfileHandler {
	return &ProfileHandler{
		store:      store,
		adminStore: adminStore,
	}
}

// GetProfile handles GET /api/v1/profile
func (h *ProfileHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := h.store.GetUserByID(userID)
	if err != nil {
		log.Error().Err(err).Int("user_id", userID).Msg("Failed to get profile")
		http.Error(w, "Failed to get profile", http.StatusInternalServerError)
		return
	}

	// Check platform admin status
	isAdmin, err := h.adminStore.IsAdmin(user.ID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to check admin status")
		isAdmin = false
	}
	user.IsPlatformAdmin = isAdmin

	// Load organization details
	org, err := h.store.GetOrganizationByID(user.OrganizationID)
	if err == nil {
		user.Organization = org
	}

	// Load roles
	roles, err := h.store.GetUserRoles(user.ID)
	if err == nil {
		user.Roles = roles
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// UpdatePasswordRequest represents a request to update user password
type UpdatePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// UpdatePassword handles PUT /api/v1/profile/password
func (h *ProfileHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req UpdatePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.NewPassword == "" {
		http.Error(w, "New password is required", http.StatusBadRequest)
		return
	}

	// Verify current password
	user, err := h.store.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	if !auth.CheckPassword(req.CurrentPassword, user.PasswordHash) {
		http.Error(w, "Incorrect current password", http.StatusUnauthorized)
		return
	}

	// Update password
	newHash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		log.Error().Err(err).Msg("Failed to hash new password")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if err := h.store.UpdateUserPassword(userID, newHash); err != nil {
		log.Error().Err(err).Msg("Failed to update password")
		http.Error(w, "Failed to update password", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
