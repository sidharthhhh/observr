package api

import (
	"encoding/json"
	"net/http"

	"github.com/observer/backend/query-service/internal/authstore"
)

// PermissionHandler handles permission endpoints
type PermissionHandler struct {
	store *authstore.Store
}

// NewPermissionHandler creates a new permission handler
func NewPermissionHandler(store *authstore.Store) *PermissionHandler {
	return &PermissionHandler{store: store}
}

// ListPermissions handles GET /api/v1/permissions
func (h *PermissionHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	permissions, err := h.store.ListPermissions()
	if err != nil {
		http.Error(w, "Failed to list permissions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(permissions)
}
