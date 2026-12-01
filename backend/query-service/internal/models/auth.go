package models

import "time"

// Organization represents a tenant in the multi-tenant system
type Organization struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Tier        string    `json:"tier"` // basic, premium
	APIKey      string    `json:"api_key,omitempty"`
	LogoURL     *string   `json:"logo_url,omitempty"`
	BrandColor  *string   `json:"brand_color,omitempty"`
	Website     *string   `json:"website,omitempty"`
	Description *string   `json:"description,omitempty"`
	Status      string    `json:"status"`               // active, suspended, deleted
	MaxUsers    int       `json:"max_users"`            // maximum allowed users
	CreatedBy   *int      `json:"created_by,omitempty"` // admin who created it
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// User represents a user in the system
type User struct {
	ID              int       `json:"id"`
	OrganizationID  int       `json:"organization_id"`
	Email           string    `json:"email"`
	PasswordHash    string    `json:"-"` // Never send password in JSON
	FullName        string    `json:"full_name"`
	IsActive        bool      `json:"is_active"`
	IsPlatformAdmin bool      `json:"is_platform_admin"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	// Relations (populated when needed)
	Organization *Organization `json:"organization,omitempty"`
	Roles        []Role        `json:"roles,omitempty"`
}

// Role represents a role in the RBAC system
type Role struct {
	ID             int          `json:"id"`
	OrganizationID *int         `json:"organization_id,omitempty"`
	Name           string       `json:"name"`
	Description    string       `json:"description"`
	IsSystem       bool         `json:"is_system"`
	Permissions    []Permission `json:"permissions,omitempty"`
}

// Permission represents a permission in the RBAC system
type Permission struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Tier        string `json:"tier,omitempty"` // empty for all tiers, "premium" for premium-only
}

// LoginRequest represents login credentials
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RegisterRequest represents organization registration
type RegisterRequest struct {
	OrgName  string `json:"org_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
	Tier     string `json:"tier"` // basic or premium
}

// TokenResponse represents JWT token response
type TokenResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	User         *User  `json:"user"`
}

// Claims represents JWT claims
type Claims struct {
	UserID         int      `json:"user_id"`
	Email          string   `json:"email"`
	OrganizationID int      `json:"organization_id"`
	Permissions    []string `json:"permissions"`
	Tier           string   `json:"tier"`
}

// InviteUserRequest represents a request to invite/create a new user
type InviteUserRequest struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	RoleIDs  []int  `json:"role_ids"`
}

// UpdateUserRequest represents a request to update user details
type UpdateUserRequest struct {
	FullName string `json:"full_name"`
	IsActive bool   `json:"is_active"`
}

// UpdateUserRolesRequest represents a request to update user roles
type UpdateUserRolesRequest struct {
	RoleIDs []int `json:"role_ids"`
}

// CreateRoleRequest represents a request to create a new role
type CreateRoleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// UpdateRoleRequest represents a request to update a role
type UpdateRoleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// UpdateRolePermissionsRequest represents a request to update role permissions
type UpdateRolePermissionsRequest struct {
	PermissionIDs []int `json:"permission_ids"`
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID             int       `json:"id"`
	OrganizationID int       `json:"organization_id"`
	UserID         *int      `json:"user_id,omitempty"`
	Action         string    `json:"action"`
	ResourceType   string    `json:"resource_type,omitempty"`
	ResourceID     *int      `json:"resource_id,omitempty"`
	Details        string    `json:"details,omitempty"` // JSON string
	IPAddress      string    `json:"ip_address,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// UpdateOrganizationRequest represents a request to update organization details
type UpdateOrganizationRequest struct {
	Name        *string `json:"name,omitempty"`
	LogoURL     *string `json:"logo_url,omitempty"`
	BrandColor  *string `json:"brand_color,omitempty"`
	Website     *string `json:"website,omitempty"`
	Description *string `json:"description,omitempty"`
}
