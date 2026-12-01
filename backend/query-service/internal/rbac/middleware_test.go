package rbac

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/models"
)

func TestRequirePermissionAndHasTier(t *testing.T) {
	protected := RequirePermission("manage_users")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Unauthenticated -> 401
	rrNoAuth := httptest.NewRecorder()
	protected.ServeHTTP(rrNoAuth, httptest.NewRequest(http.MethodGet, "/", nil))
	if rrNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rrNoAuth.Code)
	}

	// Missing permission -> 403
	viewerClaims := &models.Claims{UserID: 1, OrganizationID: 1, Permissions: []string{"view_metrics"}, Tier: "basic"}
	reqForbidden := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(
		context.WithValue(context.Background(), auth.UserContextKey, viewerClaims),
	)
	rrForbidden := httptest.NewRecorder()
	protected.ServeHTTP(rrForbidden, reqForbidden)
	if rrForbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rrForbidden.Code)
	}

	// Valid permission -> 200
	adminClaims := &models.Claims{UserID: 2, OrganizationID: 1, Permissions: []string{"manage_users"}, Tier: "premium"}
	reqAllowed := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(
		context.WithValue(context.Background(), auth.UserContextKey, adminClaims),
	)
	rrAllowed := httptest.NewRecorder()
	protected.ServeHTTP(rrAllowed, reqAllowed)
	if rrAllowed.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rrAllowed.Code)
	}

	if HasTier(viewerClaims, "premium") {
		t.Fatal("expected basic tier user not to satisfy premium requirement")
	}
	if !HasTier(adminClaims, "premium") {
		t.Fatal("expected premium tier user to satisfy premium requirement")
	}
}
