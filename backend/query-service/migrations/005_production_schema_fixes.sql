-- Migration: 005_production_schema_fixes.sql
-- Description: Add missing organization branding columns and scope custom roles by organization

-- 1. Add missing branding/metadata columns to organizations
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS logo_url TEXT;
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS brand_color VARCHAR(50);
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS website TEXT;
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS description TEXT;

-- 2. Scope custom roles to organizations (NULL = global system role)
ALTER TABLE roles ADD COLUMN IF NOT EXISTS organization_id INTEGER REFERENCES organizations(id) ON DELETE CASCADE;

-- Drop old global unique constraint on roles(name) if present
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'roles_name_key' AND conrelid = 'roles'::regclass
    ) THEN
        ALTER TABLE roles DROP CONSTRAINT roles_name_key;
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS idx_roles_system_name_unique
    ON roles(name) WHERE organization_id IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_roles_org_name_unique
    ON roles(organization_id, name) WHERE organization_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_roles_organization_id ON roles(organization_id);
