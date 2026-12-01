# Quick Start Guide - Role Management System

## Prerequisites
- PostgreSQL running on localhost:5432
- Go 1.19+
- Node.js 18+

## Setup Steps

### 1. Database Initialization

```bash
cd backend/query-service

# Option A: Use the init script
chmod +x init-db.sh
./init-db.sh

# Option B: Manual setup
createdb -U observer observer_auth
psql -U observer -d observer_auth -f migrations/001_initial_schema.sql
psql -U observer -d observer_auth -f migrations/002_seed_data.sql
```

### 2. Configure Environment

```bash
# Add to .env or export
export POSTGRES_URL="postgresql://observer:observer123@localhost:5432/observer_auth?sslmode=disable"
export JWT_SECRET="your-super-secret-key-change-in-production"
```

### 3. Start Backend

```bash
cd backend/query-service
go run cmd/main.go
```

### 4. Start Frontend

```bash
cd frontend
npm install  # if not already done
npm run dev
```

### 5. Register First Organization

1. Navigate to `http://localhost:5173/register`
2. Fill in:
   - Organization Name: "Your Org"
   - Email: admin@yourorg.com
   - Password: your password
   - Full Name: Admin User
   - Tier: premium (for full features)
3. Click Register
4. You're now logged in as admin with all permissions!

### 6. Access Settings

1. Navigate to `http://localhost:5173/settings`
2. You'll see:
   - **Users Tab**: Invite users, assign roles
   - **Roles Tab**: Create custom roles, manage permissions

## Default Roles

- **admin**: All permissions (auto-assigned to first user)
- **user**: View data + manage alerts
- **viewer**: Read-only access

## Common Tasks

### Invite a User
1. Settings > Users tab
2. Click "Invite User"
3. Enter email, name, select roles
4. Note the temporary password (send to user securely)

### Create Custom Role
1. Settings > Roles tab
2. Click "Create Role"
3. Enter name and description
4. Click "Edit Permissions" to assign specific permissions
5. Select desired permissions and save

### Assign Roles to User
1. Settings > Users tab
2. Find user, click "Edit Roles"
3. Check/uncheck roles
4. Click "Update"

## Troubleshooting

### "Failed to connect to database"
- Ensure PostgreSQL is running: `pg_isready`
- Check POSTGRES_URL environment variable
- Verify database exists: `psql -U observer -l | grep observer_auth`

### "Unauthorized" on API calls
- Check JWT_SECRET is set on backend
- Verify token in localStorage (check browser dev tools)
- Re-login if token expired

### "Permission denied" on Settings page
- User needs `manage_users` permission
- Only admin role has this by default
- Assign admin role to user or create custom role with this permission

## API Testing

```bash
# Get JWT token by logging in
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@yourorg.com","password":"yourpassword"}'

# List roles (requires manage_users permission)
curl http://localhost:8080/api/v1/roles \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"

# List users
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Next Steps

- Customize permissions in `migrations/002_seed_data.sql`
- Add email sending for user invitations
- Implement audit log viewing
- Add password reset functionality
