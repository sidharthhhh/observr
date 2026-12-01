-- Migration: 003_admin_dashboard_foundation.sql
-- Description: Add tables and columns for admin dashboard functionality

-- Create admin users table
CREATE TABLE IF NOT EXISTS admin_users (
    id SERIAL PRIMARY KEY,
    user_id INTEGER UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    is_super_admin BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_admin_users_user_id ON admin_users(user_id);
CREATE INDEX IF NOT EXISTS idx_admin_users_super_admin ON admin_users(is_super_admin);

-- Create organization resources tracking table
CREATE TABLE IF NOT EXISTS organization_resources (
    id SERIAL PRIMARY KEY,
    organization_id INTEGER NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    resource_type VARCHAR(50) NOT NULL, -- 'metrics', 'logs', 'traces'
    usage_count BIGINT DEFAULT 0,
    last_updated TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(organization_id, resource_type)
);

CREATE INDEX IF NOT EXISTS idx_org_resources_org_id ON organization_resources(organization_id);
CREATE INDEX IF NOT EXISTS idx_org_resources_type ON organization_resources(resource_type);

-- Create organization features table
CREATE TABLE IF NOT EXISTS organization_features (
    id SERIAL PRIMARY KEY,
    organization_id INTEGER NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    feature_name VARCHAR(100) NOT NULL,
    enabled BOOLEAN DEFAULT FALSE,
    enabled_at TIMESTAMP,
    enabled_by INTEGER REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(organization_id, feature_name)
);

CREATE INDEX IF NOT EXISTS idx_org_features_org_id ON organization_features(organization_id);
CREATE INDEX IF NOT EXISTS idx_org_features_enabled ON organization_features(enabled);

-- Add new columns to organizations table
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS status VARCHAR(20) DEFAULT 'active';
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS max_users INTEGER DEFAULT 50;
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS created_by INTEGER REFERENCES users(id);

-- Create trigger for organization_features updated_at
DROP TRIGGER IF EXISTS update_organization_features_updated_at ON organization_features;
CREATE TRIGGER update_organization_features_updated_at BEFORE UPDATE ON organization_features
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create trigger for admin_users updated_at
DROP TRIGGER IF EXISTS update_admin_users_updated_at ON admin_users;
CREATE TRIGGER update_admin_users_updated_at BEFORE UPDATE ON admin_users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Seed admin user: Make first user of first organization a super admin (only if users exist)
INSERT INTO admin_users (user_id, is_super_admin)
SELECT MIN(id), TRUE
FROM users
WHERE organization_id = (SELECT MIN(id) FROM organizations)
HAVING MIN(id) IS NOT NULL
ON CONFLICT (user_id) DO NOTHING;

-- Seed default features for each organization
INSERT INTO organization_features (organization_id, feature_name, enabled, enabled_at)
SELECT o.id, f.feature, TRUE, CURRENT_TIMESTAMP
FROM organizations o
CROSS JOIN (
    VALUES 
        ('metrics'),
        ('logs'),
        ('traces'),
        ('view_services'),
        ('manage_alerts'),
        ('dashboards'),
        ('analytics'),
        ('api_keys')
) AS f(feature)
ON CONFLICT (organization_id, feature_name) DO NOTHING;
