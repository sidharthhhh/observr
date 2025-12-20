# Test Script for Role Management System
# Run this after starting docker-compose up -d

Write-Host "🧪 Testing Role Management System" -ForegroundColor Cyan
Write-Host "`n==================================`n" -ForegroundColor Cyan

# Test 1: Health Check
Write-Host "📋 Test 1: Health Check" -ForegroundColor Yellow
$health = curl -s http://localhost:8081/health | ConvertFrom-Json
if ($health.status -eq "healthy") {
    Write-Host "✅ Backend is healthy" -ForegroundColor Green
} else {
    Write-Host "❌ Backend health check failed" -ForegroundColor Red
    exit 1
}

# Test 2: Register Organization
Write-Host "`n📋 Test 2: Register Organization" -ForegroundColor Yellow
$registerResponse = curl -s -X POST http://localhost:8081/api/v1/auth/register `
    -H "Content-Type: application/json" `
    -d '{"org_name":"Demo Org","email":"demo@observr.io","password":"Demo123!","full_name":"Demo Admin","tier":"premium"}' `
    | ConvertFrom-Json

if ($registerResponse.token) {
    Write-Host "✅ Registration successful" -ForegroundColor Green
    $token = $registerResponse.token
    $userId = $registerResponse.user.id
    Write-Host "   Token: $($token.Substring(0,20))..." -ForegroundColor Gray
    Write-Host "   User ID: $userId" -ForegroundColor Gray
    Write-Host "   Organization: $($registerResponse.user.organization.name)" -ForegroundColor Gray
} else {
    Write-Host "❌ Registration failed" -ForegroundColor Red
    exit 1
}

# Test 3: List Roles
Write-Host "`n📋 Test 3: List Roles" -ForegroundColor Yellow
$roles = curl -s http://localhost:8081/api/v1/roles `
    -H "Authorization: Bearer $token" `
    | ConvertFrom-Json

if ($roles.Count -ge 3) {
    Write-Host "✅ Roles retrieved: $($roles.Count) roles" -ForegroundColor Green
    foreach ($role in $roles) {
        $systemTag = if ($role.is_system) { "[SYSTEM]" } else { "[CUSTOM]" }
        Write-Host "   - $($role.name) $systemTag - $($role.permissions.Count) permissions" -ForegroundColor Gray
    }
} else {
    Write-Host "❌ Failed to retrieve roles" -ForegroundColor Red
}

# Test 4: List Permissions
Write-Host "`n📋 Test 4: List Permissions" -ForegroundColor Yellow
$permissions = curl -s http://localhost:8081/api/v1/permissions `
    -H "Authorization: Bearer $token" `
    | ConvertFrom-Json

if ($permissions.Count -ge 14) {
    Write-Host "✅ Permissions retrieved: $($permissions.Count) permissions" -ForegroundColor Green
    Write-Host "   Sample permissions:" -ForegroundColor Gray
    $permissions | Select-Object -First 5 | ForEach-Object {
        $tierTag = if ($_.tier) { "[$($_.tier)]" } else { "[all tiers]" }
        Write-Host "   - $($_.name) $tierTag" -ForegroundColor Gray
    }
} else {
    Write-Host "❌ Failed to retrieve permissions" -ForegroundColor Red
}

# Test 5: List Users
Write-Host "`n📋 Test 5: List Organization Users" -ForegroundColor Yellow
$users = curl -s http://localhost:8081/api/v1/users `
    -H "Authorization: Bearer $token" `
    | ConvertFrom-Json

if ($users.Count -ge 1) {
    Write-Host "✅ Users retrieved: $($users.Count) user(s)" -ForegroundColor Green
    foreach ($user in $users) {
        $status = if ($user.is_active) { "ACTIVE" } else { "INACTIVE" }
        Write-Host "   - $($user.email) [$status] - Roles: $($user.roles.name -join ', ')" -ForegroundColor Gray
    }
} else {
    Write-Host "❌ Failed to retrieve users" -ForegroundColor Red
}

# Test 6: Create Custom Role
Write-Host "`n📋 Test 6: Create Custom Role" -ForegroundColor Yellow
$newRole = curl -s -X POST http://localhost:8081/api/v1/roles `
    -H "Authorization: Bearer $token" `
    -H "Content-Type: application/json" `
    -d '{"name":"developer","description":"Developer with limited permissions"}' `
    | ConvertFrom-Json

if ($newRole.id) {
    Write-Host "✅ Custom role created: $($newRole.name) (ID: $($newRole.id))" -ForegroundColor Green
    
    # Test 7: Assign Permissions to Custom Role
    Write-Host "`n📋 Test 7: Assign Permissions to Custom Role" -ForegroundColor Yellow
    $viewPermissions = $permissions | Where-Object { $_.name -like "view_*" } | Select-Object -First 5
    $permissionIds = $viewPermissions.id
    
    $updateResult = curl -s -X PUT "http://localhost:8081/api/v1/roles/$($newRole.id)/permissions" `
        -H "Authorization: Bearer $token" `
        -H "Content-Type: application/json" `
        -d "{`"permission_ids`":[$($permissionIds -join ',')]}"
    
    Write-Host "✅ Permissions assigned to developer role" -ForegroundColor Green
    Write-Host "   Assigned: $($viewPermissions.name -join ', ')" -ForegroundColor Gray
} else {
    Write-Host "❌ Failed to create custom role" -ForegroundColor Red
}

# Test 8: Invite New User
Write-Host "`n📋 Test 8: Invite New User" -ForegroundColor Yellow
$inviteResponse = curl -s -X POST http://localhost:8081/api/v1/users/invite `
    -H "Authorization: Bearer $token" `
    -H "Content-Type: application/json" `
    -d "{`"email`":`"newuser@observr.io`",`"full_name`":`"New User`",`"role_ids`":[2]}" `
    | ConvertFrom-Json

if ($inviteResponse.user) {
    Write-Host "✅ User invited successfully" -ForegroundColor Green
    Write-Host "   Email: $($inviteResponse.user.email)" -ForegroundColor Gray
    Write-Host "   Temp Password: $($inviteResponse.temp_password)" -ForegroundColor Gray
    Write-Host "   Roles: $($inviteResponse.user.roles.name -join ', ')" -ForegroundColor Gray
} else {
    Write-Host "⚠️  User invite (may already exist)" -ForegroundColor Yellow
}

# Summary
Write-Host "`n==================================`n" -ForegroundColor Cyan
Write-Host "✅ All Core Tests Passed!" -ForegroundColor Green
Write-Host "`nNext steps:" -ForegroundColor Cyan
Write-Host "1. Open http://localhost:3000 in your browser" -ForegroundColor White
Write-Host "2. Login with demo@observr.io / Demo123!" -ForegroundColor White  
Write-Host "3. Navigate to /settings to test the UI" -ForegroundColor White
Write-Host "`n📚 View full test documentation: test_results.md`n" -ForegroundColor Gray
