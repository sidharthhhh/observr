-- Migration: 004_seed_super_admin.sql
-- Description: Ensure default System organization exists without hardcoded user passwords.
-- To promote a registered user to Super Admin:
--   INSERT INTO admin_users (user_id, is_super_admin)
--   SELECT id, TRUE FROM users WHERE email = '<your-email>'
--   ON CONFLICT (user_id) DO UPDATE SET is_super_admin = TRUE;

DO $$
DECLARE
    target_org_id INTEGER;
BEGIN
    SELECT id INTO target_org_id FROM organizations LIMIT 1;

    IF target_org_id IS NULL THEN
        INSERT INTO organizations (name, tier, api_key, status)
        VALUES (
            'System',
            'premium',
            'obs_' || replace(gen_random_uuid()::text, '-', '') || replace(gen_random_uuid()::text, '-', ''),
            'active'
        )
        RETURNING id INTO target_org_id;
    END IF;
END $$;
