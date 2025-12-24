# Test Data Isolation

$adminEmail = "sidharth@smarden.in"
$adminPassword = "admin123"

$smardenEmail = "vishal@smarden.in"
# Attempt default password, user might have changed it but usually in dev it stays
$smardenPassword = "password123" 

$baseUrl = "http://localhost:8081"

function Get-Token {
    param ($email, $password)
    try {
        $body = @{ email = $email; password = $password } | ConvertTo-Json
        $response = Invoke-RestMethod -Uri "$baseUrl/api/v1/auth/login" -Method Post -Body $body -ContentType "application/json"
        return $response.token
    }
    catch {
        Write-Host "Failed to login as $email : $($_.Exception.Message)"
        return $null
    }
}

function Get-Services {
    param ($token, $userLabel)
    try {
        $headers = @{ Authorization = "Bearer $token" }
        # Get start/end (last 1 hour)
        $end = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
        $start = (Get-Date).AddHours(-1).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
        
        $response = Invoke-RestMethod -Uri "$baseUrl/api/services?start=$start&end=$end" -Method Get -Headers $headers
        
        Write-Host "`n--- Services for $userLabel ---"
        if ($response.success) {
            $services = $response.data
            if ($services.Count -eq 0) {
                Write-Host "No services found."
            }
            else {
                foreach ($svc in $services) {
                    Write-Host "- $($svc.name) (Type: $($svc.type))"
                }
            }
        }
        else {
            Write-Host "API returned failure"
        }
    }
    catch {
        Write-Host "Failed to get services for $userLabel : $($_.Exception.Message)"
    }
}

Write-Host "Logging in as Admin (sidharth)..."
$adminToken = Get-Token $adminEmail $adminPassword

if ($adminToken) {
    Get-Services $adminToken "Admin User (Expect: test-go-service)"
}

Write-Host "`nLogging in as Smarden User (vishal)..."
# Note: password might be incorrect if user changed it manually, but we try default
$smardenToken = Get-Token $smardenEmail $smardenPassword

if ($smardenToken) {
    Get-Services $smardenToken "Smarden User (Expect: test-node-service)"
}
