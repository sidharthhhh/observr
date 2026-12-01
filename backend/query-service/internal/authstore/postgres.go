package authstore

import (
	"database/sql"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	_ "github.com/lib/pq"
	"github.com/observer/backend/query-service/internal/models"
)

// Store handles PostgreSQL operations for auth data
type Store struct {
	db *sql.DB
}

// NewStore creates a new auth store
func NewStore(postgresURL string) (*Store, error) {
	db, err := sql.Open("postgres", postgresURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open postgres connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	return &Store{db: db}, nil
}

// RunMigrations executes all embedded SQL migration files in alphabetical order.
// All migrations are idempotent and safe to run on every startup.
func (s *Store) RunMigrations(migrationsFS fs.FS) error {
	entries, err := fs.ReadDir(migrationsFS, ".")
	if err != nil {
		return fmt.Errorf("failed to read embedded migrations: %w", err)
	}

	var sqlFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			sqlFiles = append(sqlFiles, entry.Name())
		}
	}
	sort.Strings(sqlFiles)

	for _, name := range sqlFiles {
		content, err := fs.ReadFile(migrationsFS, name)
		if err != nil {
			return fmt.Errorf("failed to read migration %s: %w", name, err)
		}
		if _, err := s.db.Exec(string(content)); err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", name, err)
		}
	}

	return nil
}

// Close closes the database connection
func (s *Store) Close() error {
	return s.db.Close()
}

// DB returns the underlying database connection
func (s *Store) DB() *sql.DB {
	return s.db
}

// CreateOrganization creates a new organization
func (s *Store) CreateOrganization(org *models.Organization) error {
	query := `
		INSERT INTO organizations (name, tier, api_key)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`
	return s.db.QueryRow(query, org.Name, org.Tier, org.APIKey).
		Scan(&org.ID, &org.CreatedAt, &org.UpdatedAt)
}

// UpdateAPIKey updates the API key for an organization
func (s *Store) UpdateAPIKey(orgID int, apiKey string) error {
	query := `
		UPDATE organizations
		SET api_key = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	result, err := s.db.Exec(query, apiKey, orgID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// UpdateOrganization updates organization details
func (s *Store) UpdateOrganization(org *models.Organization) error {
	query := `
		UPDATE organizations
		SET name = $1, logo_url = $2, brand_color = $3, website = $4, description = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
	`
	result, err := s.db.Exec(query, org.Name, org.LogoURL, org.BrandColor, org.Website, org.Description, org.ID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// GetOrganizationByID retrieves an organization by ID
func (s *Store) GetOrganizationByID(id int) (*models.Organization, error) {
	query := `
		SELECT id, name, tier, api_key, logo_url, brand_color, website, description, created_at, updated_at 
		FROM organizations WHERE id = $1
	`

	org := &models.Organization{}
	err := s.db.QueryRow(query, id).Scan(
		&org.ID, &org.Name, &org.Tier, &org.APIKey, &org.LogoURL, &org.BrandColor, &org.Website, &org.Description, &org.CreatedAt, &org.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return org, nil
}

// CreateUser creates a new user
func (s *Store) CreateUser(user *models.User) error {
	query := `
		INSERT INTO users (organization_id, email, password_hash, full_name, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	return s.db.QueryRow(query,
		user.OrganizationID, user.Email, user.PasswordHash, user.FullName, user.IsActive,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

// GetUserByEmail retrieves a user by email
func (s *Store) GetUserByEmail(email string) (*models.User, error) {
	query := `
		SELECT id, organization_id, email, password_hash, full_name, is_active, created_at, updated_at
		FROM users WHERE email = $1
	`

	user := &models.User{}
	err := s.db.QueryRow(query, email).Scan(
		&user.ID, &user.OrganizationID, &user.Email, &user.PasswordHash,
		&user.FullName, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// GetUserByID retrieves a user by ID
func (s *Store) GetUserByID(id int) (*models.User, error) {
	query := `
		SELECT id, organization_id, email, password_hash, full_name, is_active, created_at, updated_at
		FROM users WHERE id = $1
	`

	user := &models.User{}
	err := s.db.QueryRow(query, id).Scan(
		&user.ID, &user.OrganizationID, &user.Email, &user.PasswordHash,
		&user.FullName, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// GetUserRoles retrieves roles for a user
func (s *Store) GetUserRoles(userID int) ([]models.Role, error) {
	query := `
		SELECT r.id, r.name, r.description, r.is_system
		FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Description, &role.IsSystem); err != nil {
			return nil, err
		}

		// Populate permissions for this role
		permissions, err := s.GetRolePermissions(role.ID)
		if err != nil {
			// Log error but don't fail entire request?
			// Better to fail safely or return empty permissions
			fmt.Printf("Failed to get permissions for role %d: %v\n", role.ID, err)
			permissions = []models.Permission{}
		}
		role.Permissions = permissions

		roles = append(roles, role)
	}
	return roles, nil
}

// GetRolePermissions retrieves permissions for a role
func (s *Store) GetRolePermissions(roleID int) ([]models.Permission, error) {
	query := `
		SELECT p.id, p.name, p.description, COALESCE(p.tier, '') as tier
		FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		WHERE rp.role_id = $1
	`

	rows, err := s.db.Query(query, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []models.Permission
	for rows.Next() {
		var perm models.Permission
		if err := rows.Scan(&perm.ID, &perm.Name, &perm.Description, &perm.Tier); err != nil {
			return nil, err
		}
		permissions = append(permissions, perm)
	}
	return permissions, nil
}

// GetUserPermissions retrieves all permissions for a user (through their roles)
func (s *Store) GetUserPermissions(userID int) ([]string, error) {
	query := `
		SELECT DISTINCT p.name
		FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = $1
	`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []string
	for rows.Next() {
		var perm string
		if err := rows.Scan(&perm); err != nil {
			return nil, err
		}
		permissions = append(permissions, perm)
	}
	return permissions, nil
}

// AssignRoleToUser assigns a role to a user
func (s *Store) AssignRoleToUser(userID, roleID int) error {
	query := `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := s.db.Exec(query, userID, roleID)
	return err
}

// GetRoleByName retrieves a role by name
func (s *Store) GetRoleByName(name string) (*models.Role, error) {
	query := `SELECT id, name, description, is_system FROM roles WHERE name = $1`

	role := &models.Role{}
	err := s.db.QueryRow(query, name).Scan(&role.ID, &role.Name, &role.Description, &role.IsSystem)
	if err != nil {
		return nil, err
	}
	return role, nil
}

// ListUsers lists all users in an organization
func (s *Store) ListUsers(orgID int) ([]models.User, error) {
	query := `
		SELECT id, organization_id, email, full_name, is_active, created_at, updated_at
		FROM users WHERE organization_id = $1 ORDER BY created_at DESC
	`

	rows, err := s.db.Query(query, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(
			&user.ID, &user.OrganizationID, &user.Email, &user.FullName,
			&user.IsActive, &user.CreatedAt, &user.UpdatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

// UpdateUser updates user information
func (s *Store) UpdateUser(user *models.User) error {
	query := `
		UPDATE users
		SET full_name = $1, is_active = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3
	`
	_, err := s.db.Exec(query, user.FullName, user.IsActive, user.ID)
	return err
}

// RemoveRoleFromUser removes a role from a user
func (s *Store) RemoveRoleFromUser(userID, roleID int) error {
	query := `DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2`
	_, err := s.db.Exec(query, userID, roleID)
	return err
}

// UpdateUserRoles replaces all user roles with new set
func (s *Store) UpdateUserRoles(userID int, roleIDs []int, assignedBy int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Remove existing roles
	if _, err := tx.Exec("DELETE FROM user_roles WHERE user_id = $1", userID); err != nil {
		return err
	}

	// Assign new roles
	for _, roleID := range roleIDs {
		_, err := tx.Exec(
			"INSERT INTO user_roles (user_id, role_id, assigned_by) VALUES ($1, $2, $3)",
			userID, roleID, assignedBy,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// ListRoles lists all system roles and organization-specific custom roles
func (s *Store) ListRoles(orgID int) ([]models.Role, error) {
	query := `
		SELECT id, organization_id, name, description, is_system
		FROM roles
		WHERE organization_id IS NULL OR organization_id = $1
		ORDER BY is_system DESC, name
	`

	rows, err := s.db.Query(query, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(&role.ID, &role.OrganizationID, &role.Name, &role.Description, &role.IsSystem); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, nil
}

// GetRoleByID retrieves a role by ID if it is a system role or belongs to orgID
func (s *Store) GetRoleByID(id, orgID int) (*models.Role, error) {
	query := `
		SELECT id, organization_id, name, description, is_system
		FROM roles
		WHERE id = $1 AND (organization_id IS NULL OR organization_id = $2)
	`

	role := &models.Role{}
	err := s.db.QueryRow(query, id, orgID).Scan(&role.ID, &role.OrganizationID, &role.Name, &role.Description, &role.IsSystem)
	if err != nil {
		return nil, err
	}
	return role, nil
}

// CreateRole creates a new organization-scoped custom role
func (s *Store) CreateRole(role *models.Role) error {
	query := `
		INSERT INTO roles (organization_id, name, description, is_system)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	return s.db.QueryRow(query, role.OrganizationID, role.Name, role.Description, role.IsSystem).Scan(&role.ID)
}

// UpdateRole updates a custom role belonging to the caller's organization
func (s *Store) UpdateRole(role *models.Role, orgID int) error {
	query := `
		UPDATE roles
		SET name = $1, description = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3 AND organization_id = $4 AND is_system = FALSE
	`
	result, err := s.db.Exec(query, role.Name, role.Description, role.ID, orgID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// DeleteRole deletes a custom role belonging to the caller's organization
func (s *Store) DeleteRole(id, orgID int) error {
	query := `DELETE FROM roles WHERE id = $1 AND organization_id = $2 AND is_system = FALSE`
	result, err := s.db.Exec(query, id, orgID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// ListPermissions lists all available permissions
func (s *Store) ListPermissions() ([]models.Permission, error) {
	query := `SELECT id, name, description, COALESCE(tier, '') as tier FROM permissions ORDER BY name`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []models.Permission
	for rows.Next() {
		var perm models.Permission
		if err := rows.Scan(&perm.ID, &perm.Name, &perm.Description, &perm.Tier); err != nil {
			return nil, err
		}
		permissions = append(permissions, perm)
	}
	return permissions, nil
}

// UpdateRolePermissions replaces permissions on a non-system role owned by orgID
func (s *Store) UpdateRolePermissions(roleID, orgID int, permissionIDs []int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var isSystem bool
	var roleOrgID sql.NullInt64
	err = tx.QueryRow("SELECT is_system, organization_id FROM roles WHERE id = $1", roleID).Scan(&isSystem, &roleOrgID)
	if err != nil {
		return err
	}
	if isSystem || !roleOrgID.Valid || int(roleOrgID.Int64) != orgID {
		return fmt.Errorf("cannot modify system or cross-organization role")
	}

	// Remove existing permissions
	if _, err := tx.Exec("DELETE FROM role_permissions WHERE role_id = $1", roleID); err != nil {
		return err
	}

	// Assign new permissions
	for _, permID := range permissionIDs {
		_, err := tx.Exec(
			"INSERT INTO role_permissions (role_id, permission_id) VALUES ($1, $2)",
			roleID, permID,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// CreateAuditLog creates an audit log entry
func (s *Store) CreateAuditLog(log *models.AuditLog) error {
	query := `
		INSERT INTO audit_logs (organization_id, user_id, action, resource_type, resource_id, details, ip_address)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`
	return s.db.QueryRow(
		query,
		log.OrganizationID,
		log.UserID,
		log.Action,
		log.ResourceType,
		log.ResourceID,
		log.Details,
		log.IPAddress,
	).Scan(&log.ID, &log.CreatedAt)
}

// UpdateUserPassword updates a user's password hash
func (s *Store) UpdateUserPassword(userID int, passwordHash string) error {
	query := `
		UPDATE users
		SET password_hash = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	_, err := s.db.Exec(query, userID, passwordHash)
	return err
}
