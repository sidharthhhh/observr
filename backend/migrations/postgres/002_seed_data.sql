-- Seed data for RBAC system
-- Default roles, permissions, and mappings

-- Insert default permissions
INSERT INTO permissions (name, description, tier) VALUES
    -- Basic tier permissions (available to all)
    ('view_metrics', 'View metrics and dashboard data', NULL),
    ('view_traces', 'View distributed traces', NULL),
    ('view_logs', 'View application logs', NULL),
    ('view_services', 'View service topology and health', NULL),
    ('manage_alerts', 'Create and manage alert rules', NULL),
    ('view_alerts', 'View alert notifications', NULL),
    
    -- Premium tier permissions
    ('manage_dashboards', 'Create and edit custom dashboards', 'premium'),
    ('manage_users', 'Manage organization users and roles', 'premium'),
    ('manage_integrations', 'Configure integrations and data sources', 'premium'),
    ('view_analytics', 'Access advanced analytics and reporting', 'premium'),
    ('manage_api_keys', 'Generate and manage API keys', 'premium'),
    ('view_audit_logs', 'View audit logs and compliance reports', 'premium'),
    
    -- Admin-only permissions
    ('manage_billing', 'Manage organization billing and subscription', 'premium'),
    ('manage_settings', 'Modify organization settings', NULL)
ON CONFLICT (name) DO NOTHING;

-- Insert default roles (idempotent both before and after 005_production_schema_fixes.sql)
INSERT INTO roles (name, description, is_system)
SELECT v.name, v.description, v.is_system
FROM (VALUES
    ('admin', 'Full access to all features and settings', TRUE),
    ('user', 'Standard user with ability to manage alerts and view data', TRUE),
    ('viewer', 'Read-only access to metrics, logs, and traces', TRUE)
) AS v(name, description, is_system)
WHERE NOT EXISTS (
    SELECT 1 FROM roles r WHERE r.name = v.name AND r.is_system = TRUE
);

-- Assign permissions to admin role (all permissions)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'admin' AND r.is_system = TRUE
ON CONFLICT DO NOTHING;

-- Assign permissions to user role
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'user' AND r.is_system = TRUE
AND p.name IN (
    'view_metrics',
    'view_traces',
    'view_logs',
    'view_services',
    'manage_alerts',
    'view_alerts'
)
ON CONFLICT DO NOTHING;

-- Assign permissions to viewer role (read-only)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'viewer' AND r.is_system = TRUE
AND p.name IN (
    'view_metrics',
    'view_traces',
    'view_logs',
    'view_services',
    'view_alerts'
)
ON CONFLICT DO NOTHING;
