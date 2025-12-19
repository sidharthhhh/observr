# Observr Alert Feature Verification Script

$ErrorActionPreference = "Continue" # Don't stop on stderr from docker logs
$BaseUrl = "http://localhost:8082/api/v1/alerts"

Write-Host "1. Testing Create Alert Rule..."
$Body = @{
    name      = "Integration Test Rule"
    query     = "LATENCY_HIGH"
    threshold = 500
    duration  = "5m"
    email     = "swayam1044@gmail.com"
} | ConvertTo-Json -Depth 5

try {
    $Response = Invoke-RestMethod -Uri $BaseUrl -Method Post -Body $Body -ContentType "application/json" -ErrorAction Stop
    Write-Host "   [SUCCESS] Rule Created."
}
catch {
    Write-Error "   [FAILED] Could not create rule. Exception: $($_.Exception.Message)"
    Write-Host "   Ensure alert-service is running on port 8082."
    exit 1
}

Write-Host "`n2. Verifying Rule Existence..."
try {
    $Rules = Invoke-RestMethod -Uri $BaseUrl -Method Get -ErrorAction Stop
    $TestRule = $Rules | Where-Object { $_.name -eq "Integration Test Rule" }

    if ($TestRule) {
        Write-Host "   [SUCCESS] Rule found in list (ID: $($TestRule.id))."
    }
    else {
        Write-Error "   [FAILED] Rule not found in list."
        exit 1
    }
}
catch {
    Write-Error "   [FAILED] Could not list rules. Exception: $($_.Exception.Message)"
    exit 1
}

Write-Host "`n3. Waiting 10s for Evaluator..."
Start-Sleep -Seconds 10

Write-Host "`n4. Checking Service Logs for Email Trigger..."
# Capture all output, treating stderr as text
$Logs = docker logs observer-alerts 2>&1 | Out-String

if ($Logs -match "Sending email alert") {
    Write-Host "   [SUCCESS] Email trigger log found."
}
else {
    Write-Warning "   [WARNING] Email trigger not found yet. Evaluator runs every minute, so it might take longer."
}

if ($TestRule) {
    Write-Host "`n5. Testing Delete Rule..."
    try {
        Invoke-RestMethod -Uri "$BaseUrl/$($TestRule.id)" -Method Delete -ErrorAction Stop
        Write-Host "   [SUCCESS] Rule Deleted."
    }
    catch {
        Write-Error "   [FAILED] Could not delete rule. Exception: $($_.Exception.Message)"
    }
}

Write-Host "`n--- Verification Complete ---"
