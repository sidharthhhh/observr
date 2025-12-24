package models

import "time"

// OrganizationWithStats extends Organization with usage statistics
type OrganizationWithStats struct {
	Organization
	UserCount int `json:"user_count"`
}

// OrganizationResource tracks resource usage per organization
type OrganizationResource struct {
	ID             int       `json:"id"`
	OrganizationID int       `json:"organization_id"`
	ResourceType   string    `json:"resource_type"` // metrics, logs, traces
	UsageCount     int64     `json:"usage_count"`
	LastUpdated    time.Time `json:"last_updated"`
}

// OrganizationFeature tracks which features are enabled for an organization
type OrganizationFeature struct {
	ID             int        `json:"id"`
	OrganizationID int        `json:"organization_id"`
	FeatureName    string     `json:"feature_name"`
	Enabled        bool       `json:"enabled"`
	EnabledAt      *time.Time `json:"enabled_at,omitempty"`
	EnabledBy      *int       `json:"enabled_by,omitempty"`
}

// AdminOrganizationRequest for creating/updating organizations as admin
type AdminOrganizationRequest struct {
	Name        string `json:"name"`
	Tier        string `json:"tier"`      // basic or premium
	MaxUsers    int    `json:"max_users"` // maximum users allowed
	LogoURL     string `json:"logo_url,omitempty"`
	BrandColor  string `json:"brand_color,omitempty"`
	Website     string `json:"website,omitempty"`
	Description string `json:"description,omitempty"`
}

// AdminUserRequest for creating users as admin
type AdminUserRequest struct {
	Email          string `json:"email"`
	FullName       string `json:"full_name"`
	OrganizationID int    `json:"organization_id"`
	Password       string `json:"password"` // optional, generate if not provided
	RoleIDs        []int  `json:"role_ids"`
}

// FeatureToggleRequest for enabling/disabling features
type FeatureToggleRequest struct {
	FeatureName string `json:"feature_name"`
	Enabled     bool   `json:"enabled"`
}
