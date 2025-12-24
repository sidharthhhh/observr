package admin

import (
	"database/sql"
	"fmt"

	"github.com/observer/backend/query-service/internal/models"
)

// Store handles admin-specific database operations
type Store struct {
	db *sql.DB
}

// NewStore creates a new admin store
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// IsAdmin checks if a user is an admin
func (s *Store) IsAdmin(userID int) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM admin_users WHERE user_id = $1)`
	var isAdmin bool
	err := s.db.QueryRow(query, userID).Scan(&isAdmin)
	return isAdmin, err
}

// IsSuperAdmin checks if a user is a super admin
func (s *Store) IsSuperAdmin(userID int) (bool, error) {
	query := `SELECT is_super_admin FROM admin_users WHERE user_id = $1`
	var isSuperAdmin bool
	err := s.db.QueryRow(query, userID).Scan(&isSuperAdmin)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return isSuperAdmin, err
}

// CreateAdmin creates an admin user
func (s *Store) CreateAdmin(userID int, isSuperAdmin bool) error {
	query := `
		INSERT INTO admin_users (user_id, is_super_admin)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE 
		SET is_super_admin = $2, updated_at = CURRENT_TIMESTAMP
	`
	_, err := s.db.Exec(query, userID, isSuperAdmin)
	return err
}

// RemoveAdmin removes admin privileges from a user
func (s *Store) RemoveAdmin(userID int) error {
	query := `DELETE FROM admin_users WHERE user_id = $1`
	_, err := s.db.Exec(query, userID)
	return err
}

// ListAllOrganizations lists all organizations (admin only)
func (s *Store) ListAllOrganizations() ([]models.OrganizationWithStats, error) {
	query := `
		SELECT 
			o.id, o.name, o.tier, o.status, o.max_users, o.created_at,
			COUNT(DISTINCT u.id) as user_count
		FROM organizations o
		LEFT JOIN users u ON o.id = u.organization_id AND u.is_active = TRUE
		GROUP BY o.id
		ORDER BY o.created_at DESC
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orgs []models.OrganizationWithStats
	for rows.Next() {
		var org models.OrganizationWithStats
		err := rows.Scan(
			&org.ID, &org.Name, &org.Tier, &org.Status, &org.MaxUsers, &org.CreatedAt,
			&org.UserCount,
		)
		if err != nil {
			return nil, err
		}
		orgs = append(orgs, org)
	}
	return orgs, nil
}

// CreateOrganizationAsAdmin creates an organization as admin
func (s *Store) CreateOrganizationAsAdmin(org *models.Organization, adminUserID int) error {
	query := `
		INSERT INTO organizations (name, tier, api_key, status, max_users, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	return s.db.QueryRow(
		query,
		org.Name, org.Tier, org.APIKey, "active", org.MaxUsers, adminUserID,
	).Scan(&org.ID, &org.CreatedAt, &org.UpdatedAt)
}

// GetOrganizationResources gets resource usage for an organization
func (s *Store) GetOrganizationResources(orgID int) ([]models.OrganizationResource, error) {
	query := `
		SELECT id, organization_id, resource_type, usage_count, last_updated
		FROM organization_resources
		WHERE organization_id = $1
		ORDER BY resource_type
	`

	rows, err := s.db.Query(query, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var resources []models.OrganizationResource
	for rows.Next() {
		var r models.OrganizationResource
		if err := rows.Scan(&r.ID, &r.OrganizationID, &r.ResourceType, &r.UsageCount, &r.LastUpdated); err != nil {
			return nil, err
		}
		resources = append(resources, r)
	}
	return resources, nil
}

// UpdateResourceUsage updates resource usage count
func (s *Store) UpdateResourceUsage(orgID int, resourceType string, count int64) error {
	query := `
		INSERT INTO organization_resources (organization_id, resource_type, usage_count, last_updated)
		VALUES ($1, $2, $3, CURRENT_TIMESTAMP)
		ON CONFLICT (organization_id, resource_type)
		DO UPDATE SET usage_count = $3, last_updated = CURRENT_TIMESTAMP
	`
	_, err := s.db.Exec(query, orgID, resourceType, count)
	return err
}

// GetOrganizationFeatures gets enabled features for an organization
func (s *Store) GetOrganizationFeatures(orgID int) ([]models.OrganizationFeature, error) {
	query := `
		SELECT id, organization_id, feature_name, enabled, enabled_at, enabled_by
		FROM organization_features
		WHERE organization_id = $1
		ORDER BY feature_name
	`

	rows, err := s.db.Query(query, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var features []models.OrganizationFeature
	for rows.Next() {
		var f models.OrganizationFeature
		if err := rows.Scan(&f.ID, &f.OrganizationID, &f.FeatureName, &f.Enabled, &f.EnabledAt, &f.EnabledBy); err != nil {
			return nil, err
		}
		features = append(features, f)
	}
	return features, nil
}

// ToggleOrganizationFeature enables/disables a feature for an organization
func (s *Store) ToggleOrganizationFeature(orgID int, featureName string, enabled bool, adminUserID int) error {
	query := `
		INSERT INTO organization_features (organization_id, feature_name, enabled, enabled_at, enabled_by)
		VALUES ($1, $2, $3, CURRENT_TIMESTAMP, $4)
		ON CONFLICT (organization_id, feature_name)
		DO UPDATE SET 
			enabled = $3,
			enabled_at = CASE WHEN $3 THEN CURRENT_TIMESTAMP ELSE organization_features.enabled_at END,
			enabled_by = CASE WHEN $3 THEN $4 ELSE organization_features.enabled_by END,
			updated_at = CURRENT_TIMESTAMP
	`
	_, err := s.db.Exec(query, orgID, featureName, enabled, adminUserID)
	return err
}

// ListAllUsers lists all users across all organizations (admin only)
func (s *Store) ListAllUsers() ([]models.User, error) {
	query := `
		SELECT u.id, u.organization_id, u.email, u.full_name, u.is_active, u.created_at, u.updated_at,
		       o.name as org_name
		FROM users u
		JOIN organizations o ON u.organization_id = o.id
		ORDER BY u.created_at DESC
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		var orgName string
		err := rows.Scan(
			&user.ID, &user.OrganizationID, &user.Email, &user.FullName,
			&user.IsActive, &user.CreatedAt, &user.UpdatedAt, &orgName,
		)
		if err != nil {
			return nil, err
		}
		user.Organization = &models.Organization{Name: orgName}
		users = append(users, user)
	}
	return users, nil
}

// UpdateOrganizationStatus updates organization status (active/suspended/deleted)
func (s *Store) UpdateOrganizationStatus(orgID int, status string) error {
	query := `UPDATE organizations SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
	result, err := s.db.Exec(query, status, orgID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("organization not found")
	}
	return nil
}

// UpdateOrganizationDetails updates organization details (admin only - includes Tier and MaxUsers)
func (s *Store) UpdateOrganizationDetails(org *models.Organization) error {
	query := `
		UPDATE organizations
		SET name = $1, tier = $2, max_users = $3, website = $4, description = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
	`
	result, err := s.db.Exec(query, org.Name, org.Tier, org.MaxUsers, org.Website, org.Description, org.ID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("organization not found")
	}
	return nil
}

// DeleteOrganization permanently deletes an organization
func (s *Store) DeleteOrganization(orgID int) error {
	query := `DELETE FROM organizations WHERE id = $1`
	result, err := s.db.Exec(query, orgID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("organization not found")
	}
	return nil
}

// DeleteUser permanently deletes a user
func (s *Store) DeleteUser(userID int) error {
	query := `DELETE FROM users WHERE id = $1`
	result, err := s.db.Exec(query, userID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}
