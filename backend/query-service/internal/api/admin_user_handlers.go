package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/observer/backend/query-service/internal/admin"
	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/authstore"
	"github.com/observer/backend/query-service/internal/models"
	"github.com/rs/zerolog/log"
)

// AdminUserHandler handles admin user management across all organizations
type AdminUserHandler struct {
	adminStore *admin.Store
	authStore  *authstore.Store
}

// NewAdminUserHandler creates a new admin user handler
func NewAdminUserHandler(adminStore *admin.Store, authStore *authstore.Store) *AdminUserHandler {
	return &AdminUserHandler{
		adminStore: adminStore,
		authStore:  authStore,
	}
}

// ListAllUsers lists all users across all organizations
func (h *AdminUserHandler) ListAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.adminStore.ListAllUsers()
	if err != nil {
		log.Error().Err(err).Msg("Failed to list users")
		http.Error(w, "Failed to list users", http.StatusInternalServerError)
		return
	}

	// Load roles for each user
	for i := range users {
		roles, err := h.authStore.GetUserRoles(users[i].ID)
		if err != nil {
			log.Warn().Err(err).Int("user_id", users[i].ID).Msg("Failed to load user roles")
			continue
		}
		users[i].Roles = roles
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// CreateUser creates a new user in specified organization
func (h *AdminUserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.AdminUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate
	if req.Email == "" || req.OrganizationID == 0 {
		http.Error(w, "Email and organization_id are required", http.StatusBadRequest)
		return
	}

	// Generate password if not provided
	password := req.Password
	if password == "" {
		var err error
		password, err = auth.GenerateRandomPassword(16)
		if err != nil {
			log.Error().Err(err).Msg("Failed to generate password")
			http.Error(w, "Failed to generate password", http.StatusInternalServerError)
			return
		}
	}

	// Hash password
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		log.Error().Err(err).Msg("Failed to hash password")
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	// Create user
	user := &models.User{
		OrganizationID: req.OrganizationID,
		Email:          req.Email,
		PasswordHash:   passwordHash,
		FullName:       req.FullName,
		IsActive:       true,
	}

	if err := h.authStore.CreateUser(user); err != nil {
		log.Error().Err(err).Msg("Failed to create user")
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	// Assign roles
	if len(req.RoleIDs) > 0 {
		if err := h.authStore.UpdateUserRoles(user.ID, req.RoleIDs, claims.UserID); err != nil {
			log.Error().Err(err).Msg("Failed to assign roles")
		}
	} else {
		// Assign default "user" role
		userRole, err := h.authStore.GetRoleByName("user")
		if err == nil {
			h.authStore.AssignRoleToUser(user.ID, userRole.ID)
		}
	}

	// Return user with temp password
	response := map[string]interface{}{
		"user":          user,
		"temp_password": password,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// UpdateUserRoles updates roles for a user (admin can assign to any user)
func (h *AdminUserHandler) UpdateUserRoles(w http.ResponseWriter, r *http.Request) {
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

	var req struct {
		RoleIDs []int `json:"role_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.authStore.UpdateUserRoles(userID, req.RoleIDs, claims.UserID); err != nil {
		log.Error().Err(err).Msg("Failed to update user roles")
		http.Error(w, "Failed to update user roles", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

// ToggleUserStatus activates/deactivates a user
func (h *AdminUserHandler) ToggleUserStatus(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get user to check existence
	user, err := h.authStore.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	user.IsActive = req.IsActive
	if err := h.authStore.UpdateUser(user); err != nil {
		log.Error().Err(err).Msg("Failed to update user status")
		http.Error(w, "Failed to update user status", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

// MakeUserAdmin makes a user an admin or super admin
func (h *AdminUserHandler) MakeUserAdmin(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req struct {
		IsSuperAdmin bool `json:"is_super_admin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.adminStore.CreateAdmin(userID, req.IsSuperAdmin); err != nil {
		log.Error().Err(err).Msg("Failed to make user admin")
		http.Error(w, "Failed to make user admin", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "admin_granted"})
}

// RemoveUserAdmin removes admin privileges from a user
func (h *AdminUserHandler) RemoveUserAdmin(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if err := h.adminStore.RemoveAdmin(userID); err != nil {
		log.Error().Err(err).Msg("Failed to remove admin")
		http.Error(w, "Failed to remove admin", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "admin_removed"})
}

// DeleteUser permanently deletes a user
func (h *AdminUserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if err := h.adminStore.DeleteUser(userID); err != nil {
		log.Error().Err(err).Msg("Failed to delete user")
		http.Error(w, "Failed to delete user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ResetUserPassword resets a user's password (admin only)
func (h *AdminUserHandler) ResetUserPassword(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Password == "" {
		http.Error(w, "Password is required", http.StatusBadRequest)
		return
	}

	// Hash password
	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		log.Error().Err(err).Msg("Failed to hash password")
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	if err := h.authStore.UpdateUserPassword(userID, passwordHash); err != nil {
		log.Error().Err(err).Msg("Failed to reset user password")
		http.Error(w, "Failed to reset user password", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "password_reset"})
}

// MakeOrgAdmin makes a user an admin of their organization
func (h *AdminUserHandler) MakeOrgAdmin(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Get user to find their organization
	_, err = h.authStore.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Get 'admin' role
	adminRole, err := h.authStore.GetRoleByName("admin")
	if err != nil {
		log.Error().Err(err).Msg("Failed to find admin role")
		http.Error(w, "Admin role not defined", http.StatusInternalServerError)
		return
	}

	// Check if already has role
	hasRole := false
	userRoles, err := h.authStore.GetUserRoles(userID)
	if err == nil {
		for _, r := range userRoles {
			if r.ID == adminRole.ID {
				hasRole = true
				break
			}
		}
	}

	if !hasRole {
		// Assign admin role. Claims.UserID is passed as 'assigned_by'
		claims, ok := auth.GetUserFromContext(r.Context())
		assignedBy := 0
		if ok {
			assignedBy = claims.UserID
		}

		// We use AssignRoleToUser which is a direct assignment
		if err := h.authStore.AssignRoleToUser(userID, adminRole.ID); err != nil {
			log.Error().Err(err).Msg("Failed to assign admin role")
			http.Error(w, "Failed to assign admin role", http.StatusInternalServerError)
			return
		}

		// Log the action (optional but good for audit)
		log.Info().Int("user_id", userID).Int("assigned_by", assignedBy).Msg("User promoted to Org Admin")
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "org_admin_granted"})
}

// RemoveOrgAdmin removes admin privileges from a user
func (h *AdminUserHandler) RemoveOrgAdmin(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Get 'admin' role
	adminRole, err := h.authStore.GetRoleByName("admin")
	if err != nil {
		log.Error().Err(err).Msg("Failed to find admin role")
		http.Error(w, "Admin role not defined", http.StatusInternalServerError)
		return
	}

	// Remove role
	if err := h.authStore.RemoveRoleFromUser(userID, adminRole.ID); err != nil {
		log.Error().Err(err).Msg("Failed to remove admin role")
		http.Error(w, "Failed to remove admin role", http.StatusInternalServerError)
		return
	}

	// Log action
	claims, ok := auth.GetUserFromContext(r.Context())
	removedBy := 0
	if ok {
		removedBy = claims.UserID
	}
	log.Info().Int("user_id", userID).Int("removed_by", removedBy).Msg("User demoted from Org Admin")

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "org_admin_removed"})
}
