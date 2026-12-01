package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/observer/backend/query-service/internal/models"
)

func TestPasswordAndAPIKey(t *testing.T) {
	hash, err := HashPassword("S3cur3Pass!")
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}
	if !CheckPassword("S3cur3Pass!", hash) {
		t.Fatal("expected password check to succeed")
	}
	if CheckPassword("wrong", hash) {
		t.Fatal("expected wrong password check to fail")
	}

	key, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("failed to generate API key: %v", err)
	}
	if !strings.HasPrefix(key, "obs_") || len(key) < 20 {
		t.Fatalf("unexpected API key format: %q", key)
	}
}

func TestJWTAndMiddleware(t *testing.T) {
	InitJWT("unit-test-secret-key-32-chars-min")

	user := &models.User{ID: 10, Email: "admin@acme.test", OrganizationID: 3}
	org := &models.Organization{ID: 3, Tier: "basic"}
	perms := []string{"view_metrics", "manage_users"}

	token, err := GenerateToken(user, org, perms)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	claims, err := ValidateToken(token)
	if err != nil {
		t.Fatalf("failed to validate token: %v", err)
	}
	if claims.UserID != 10 || claims.OrganizationID != 3 || claims.Tier != "basic" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	if _, err := ValidateToken("invalid.token.value"); err == nil {
		t.Fatal("expected error for invalid token")
	}

	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		orgID, ok := GetOrganizationIDFromRequest(r)
		if !ok || orgID != 3 {
			t.Fatalf("expected orgID 3 in context, got %d (ok=%v)", orgID, ok)
		}
		w.WriteHeader(http.StatusOK)
	}))

	// Missing auth header -> 401
	rr1 := httptest.NewRecorder()
	handler.ServeHTTP(rr1, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr1.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without header, got %d", rr1.Code)
	}

	// Valid Bearer token -> 200
	reqOK := httptest.NewRequest(http.MethodGet, "/", nil)
	reqOK.Header.Set("Authorization", "Bearer "+token)
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, reqOK)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid token, got %d", rr2.Code)
	}
}
