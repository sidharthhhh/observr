package api

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/authstore"
	"github.com/observer/backend/query-service/internal/email"
	"github.com/observer/backend/query-service/internal/models"
	"github.com/rs/zerolog/log"
)

// UserHandler handles user management endpoints
type UserHandler struct {
	store        *authstore.Store
	emailService *email.EmailService
}

// NewUserHandler creates a new user handler
func NewUserHandler(store *authstore.Store, emailService *email.EmailService) *UserHandler {
	return &UserHandler{
		store:        store,
		emailService: emailService,
	}
}

// ListUsers handles GET /api/v1/users
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	users, err := h.store.ListUsers(orgID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to list users")
		http.Error(w, "Failed to list users", http.StatusInternalServerError)
		return
	}

	// Load roles for each user
	for i := range users {
		roles, err := h.store.GetUserRoles(users[i].ID)
		if err != nil {
			log.Error().Err(err).Int("user_id", users[i].ID).Msg("Failed to get user roles")
			continue
		}
		users[i].Roles = roles
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// GetUser handles GET /api/v1/users/:id
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := h.store.GetUserByID(id)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Verify user belongs to same organization
	if user.OrganizationID != orgID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Load roles and permissions
	roles, err := h.store.GetUserRoles(user.ID)
	if err != nil {
		log.Error().Err(err).Int("user_id", user.ID).Msg("Failed to get user roles")
	} else {
		user.Roles = roles
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// InviteUser handles POST /api/v1/users/invite
func (h *UserHandler) InviteUser(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID, ok := auth.GetUserIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.InviteUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		http.Error(w, "Email is required", http.StatusBadRequest)
		return
	}

	// Generate temporary password
	tempPassword, err := generateTempPassword()
	if err != nil {
		log.Error().Err(err).Msg("Failed to generate temp password")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Hash password
	passwordHash, err := auth.HashPassword(tempPassword)
	if err != nil {
		log.Error().Err(err).Msg("Failed to hash password")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Create user
	user := &models.User{
		OrganizationID: orgID,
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

	// Assign roles
	if len(req.RoleIDs) > 0 {
		if err := h.store.UpdateUserRoles(user.ID, req.RoleIDs, userID); err != nil {
			log.Error().Err(err).Msg("Failed to assign roles")
			// Don't fail the request, user is created
		}
	}

	// Send invitation email
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}
	loginURL := frontendURL + "/login"

	if err := h.emailService.SendInvitation(req.Email, tempPassword, loginURL); err != nil {
		log.Error().Err(err).Str("email", req.Email).Msg("Failed to send invitation email")
		// We still indicate success since the user was created.
		// In a real app, we might want to return a warning or have a "resend invite" endpoint.
	}

	// Load roles for response
	roles, err := h.store.GetUserRoles(user.ID)
	if err == nil {
		user.Roles = roles
	}

	// Return user WITHOUT temp password
	response := map[string]interface{}{
		"user":    user,
		"message": "Invitation sent successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// UpdateUser handles PUT /api/v1/users/:id
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Get existing user
	user, err := h.store.GetUserByID(id)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Verify user belongs to same organization
	if user.OrganizationID != orgID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user.FullName = req.FullName
	user.IsActive = req.IsActive

	if err := h.store.UpdateUser(user); err != nil {
		log.Error().Err(err).Msg("Failed to update user")
		http.Error(w, "Failed to update user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// UpdateUserRoles handles PUT /api/v1/users/:id/roles
func (h *UserHandler) UpdateUserRoles(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	currentUserID, ok := auth.GetUserIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Get existing user
	user, err := h.store.GetUserByID(id)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Verify user belongs to same organization
	if user.OrganizationID != orgID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var req models.UpdateUserRolesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.store.UpdateUserRoles(id, req.RoleIDs, currentUserID); err != nil {
		log.Error().Err(err).Msg("Failed to update user roles")
		http.Error(w, "Failed to update user roles", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteUser handles DELETE /api/v1/users/:id (deactivates user)
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Get existing user
	user, err := h.store.GetUserByID(id)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Verify user belongs to same organization
	if user.OrganizationID != orgID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Deactivate user
	user.IsActive = false
	if err := h.store.UpdateUser(user); err != nil {
		log.Error().Err(err).Msg("Failed to deactivate user")
		http.Error(w, "Failed to deactivate user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// generateTempPassword generates a random temporary password
func generateTempPassword() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b)[:16], nil
}
