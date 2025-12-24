package api

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"

	"github.com/observer/backend/query-service/internal/admin"
	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/authstore"
	"github.com/observer/backend/query-service/internal/models"
	"github.com/rs/zerolog/log"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	store      *authstore.Store
	adminStore *admin.Store
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(store *authstore.Store, adminStore *admin.Store) *AuthHandler {
	return &AuthHandler{
		store:      store,
		adminStore: adminStore,
	}
}

// Register handles organization registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.Email == "" || req.Password == "" || req.OrgName == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	if req.Tier == "" {
		req.Tier = "basic" // Default to basic tier
	}

	// Hash password
	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		log.Error().Err(err).Msg("Failed to hash password")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Generate API key
	apiKey, err := generateAPIKey()
	if err != nil {
		log.Error().Err(err).Msg("Failed to generate API key")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Create organization
	org := &models.Organization{
		Name:   req.OrgName,
		Tier:   req.Tier,
		APIKey: apiKey,
	}
	if err := h.store.CreateOrganization(org); err != nil {
		log.Error().Err(err).Msg("Failed to create organization")
		http.Error(w, "Failed to create organization", http.StatusInternalServerError)
		return
	}

	// Create admin user
	user := &models.User{
		OrganizationID: org.ID,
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

	// Assign admin role
	adminRole, err := h.store.GetRoleByName("admin")
	if err != nil {
		log.Error().Err(err).Msg("Failed to get admin role")
		http.Error(w, "Failed to assign admin role", http.StatusInternalServerError)
		return
	}

	if err := h.store.AssignRoleToUser(user.ID, adminRole.ID); err != nil {
		log.Error().Err(err).Msg("Failed to assign role")
		http.Error(w, "Failed to assign role", http.StatusInternalServerError)
		return
	}

	// Check platform admin status (likely false for new registrations, but good to check)
	isAdmin, _ := h.adminStore.IsAdmin(user.ID)
	user.IsPlatformAdmin = isAdmin

	// Load user roles for response
	roles, err := h.store.GetUserRoles(user.ID)
	if err == nil {
		user.Roles = roles
	}

	// Get user permissions
	permissions, err := h.store.GetUserPermissions(user.ID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get permissions")
		http.Error(w, "Failed to get permissions", http.StatusInternalServerError)
		return
	}

	// Generate JWT token
	token, err := auth.GenerateToken(user, org, permissions)
	if err != nil {
		log.Error().Err(err).Msg("Failed to generate token")
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Send response
	user.Organization = org
	response := models.TokenResponse{
		Token: token,
		User:  user,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// Login handles user login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get user by email
	user, err := h.store.GetUserByEmail(req.Email)
	if err != nil {
		log.Warn().Err(err).Str("email", req.Email).Msg("Login failed: User not found")
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Check password
	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		log.Warn().Str("email", req.Email).Msg("Login failed: Password mismatch")
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Check if user is active
	if !user.IsActive {
		log.Warn().Str("email", req.Email).Msg("Login failed: User inactive")
		http.Error(w, "Account is disabled", http.StatusForbidden)
		return
	}

	// Check platform admin status
	isAdmin, err := h.adminStore.IsAdmin(user.ID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to check admin status")
		// Don't fail login, just treat as non-admin
		isAdmin = false
	}
	user.IsPlatformAdmin = isAdmin

	// Get organization
	org, err := h.store.GetOrganizationByID(user.OrganizationID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get organization")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Load user roles for response
	roles, err := h.store.GetUserRoles(user.ID)
	if err == nil {
		user.Roles = roles
	}

	// Get user permissions
	permissions, err := h.store.GetUserPermissions(user.ID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get permissions")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Generate JWT token
	token, err := auth.GenerateToken(user, org, permissions)
	if err != nil {
		log.Error().Err(err).Msg("Failed to generate token")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Send response
	user.Organization = org
	response := models.TokenResponse{
		Token: token,
		User:  user,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// generateAPIKey generates a random API key
func generateAPIKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
