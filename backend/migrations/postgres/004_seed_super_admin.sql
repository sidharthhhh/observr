-- Migration: 004_seed_super_admin.sql
-- Description: Seed system organization and super admin user

DO $$
DECLARE
    target_org_id INTEGER;
    new_user_id INTEGER;
BEGIN
    -- 1. Ensure there is at least one organization
    SELECT id INTO target_org_id FROM organizations LIMIT 1;
    
    IF target_org_id IS NULL THEN
        INSERT INTO organizations (name, tier, api_key, status)
        VALUES ('System', 'premium', 'system_key_001', 'active')
        RETURNING id INTO target_org_id;
    END IF;

    -- 2. Create/Update Admin User
    INSERT INTO users (organization_id, email, password_hash, full_name, is_active)
    VALUES (target_org_id, 'admin@gmail.com', '$2a$12$Xs/WvkcGzJlncAe4/hkrXeePnI8UTuaFAOFv8/bdj73jC0fRKXi1m', 'Super Admin', TRUE)
    ON CONFLICT (email) DO UPDATE 
    SET password_hash = EXCLUDED.password_hash, is_active = TRUE
    RETURNING id INTO new_user_id;

    IF new_user_id IS NULL THEN
        SELECT id INTO new_user_id FROM users WHERE email = 'admin@gmail.com';
    END IF;

    -- 3. Grant Super Admin Privileges
    INSERT INTO admin_users (user_id, is_super_admin)
    VALUES (new_user_id, TRUE)
    ON CONFLICT (user_id) DO UPDATE 
    SET is_super_admin = TRUE;
    
END $$;
