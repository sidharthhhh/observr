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

// RoleHandler handles role management endpoints
type RoleHandler struct {
	store *authstore.Store
}

// NewRoleHandler creates a new role handler
func NewRoleHandler(store *authstore.Store) *RoleHandler {
	return &RoleHandler{store: store}
}

// ListRoles handles GET /api/v1/roles
func (h *RoleHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	roles, err := h.store.ListRoles(orgID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to list roles")
		http.Error(w, "Failed to list roles", http.StatusInternalServerError)
		return
	}

	// Load permissions for each role
	for i := range roles {
		permissions, err := h.store.GetRolePermissions(roles[i].ID)
		if err != nil {
			log.Error().Err(err).Int("role_id", roles[i].ID).Msg("Failed to get role permissions")
			continue
		}
		roles[i].Permissions = permissions
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(roles)
}

// GetRole handles GET /api/v1/roles/:id
func (h *RoleHandler) GetRole(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid role ID", http.StatusBadRequest)
		return
	}

	role, err := h.store.GetRoleByID(id, orgID)
	if err != nil {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}

	// Load permissions
	permissions, err := h.store.GetRolePermissions(role.ID)
	if err != nil {
		log.Error().Err(err).Int("role_id", role.ID).Msg("Failed to get role permissions")
	} else {
		role.Permissions = permissions
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(role)
}

// CreateRole handles POST /api/v1/roles
func (h *RoleHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.CreateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "Role name is required", http.StatusBadRequest)
		return
	}

	role := &models.Role{
		OrganizationID: &orgID,
		Name:           req.Name,
		Description:    req.Description,
		IsSystem:       false, // Custom roles are never system roles
	}

	if err := h.store.CreateRole(role); err != nil {
		log.Error().Err(err).Msg("Failed to create role")
		http.Error(w, "Failed to create role", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(role)
}

// UpdateRole handles PUT /api/v1/roles/:id
func (h *RoleHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid role ID", http.StatusBadRequest)
		return
	}

	var req models.UpdateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	role := &models.Role{
		ID:             id,
		OrganizationID: &orgID,
		Name:           req.Name,
		Description:    req.Description,
	}

	if err := h.store.UpdateRole(role, orgID); err != nil {
		log.Error().Err(err).Msg("Failed to update role")
		http.Error(w, "Failed to update role or role is a system role", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(role)
}

// DeleteRole handles DELETE /api/v1/roles/:id
func (h *RoleHandler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid role ID", http.StatusBadRequest)
		return
	}

	if err := h.store.DeleteRole(id, orgID); err != nil {
		log.Error().Err(err).Msg("Failed to delete role")
		http.Error(w, "Failed to delete role or role is a system role", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetRolePermissions handles GET /api/v1/roles/:id/permissions
func (h *RoleHandler) GetRolePermissions(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid role ID", http.StatusBadRequest)
		return
	}

	if _, err := h.store.GetRoleByID(id, orgID); err != nil {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}

	permissions, err := h.store.GetRolePermissions(id)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get role permissions")
		http.Error(w, "Failed to get role permissions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(permissions)
}

// UpdateRolePermissions handles PUT /api/v1/roles/:id/permissions
func (h *RoleHandler) UpdateRolePermissions(w http.ResponseWriter, r *http.Request) {
	orgID, ok := auth.GetOrganizationIDFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid role ID", http.StatusBadRequest)
		return
	}

	var req models.UpdateRolePermissionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.store.UpdateRolePermissions(id, orgID, req.PermissionIDs); err != nil {
		log.Error().Err(err).Msg("Failed to update role permissions")
		http.Error(w, "Failed to update role permissions (cannot modify system or other org roles)", http.StatusForbidden)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
