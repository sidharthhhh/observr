# End-to-end smoke test for the Observr platform (Windows PowerShell).
$ErrorActionPreference = "Stop"

$IngestUrl = if ($env:INGEST_URL) { $env:INGEST_URL } else { "http://localhost:8080" }
$QueryUrl = if ($env:QUERY_URL) { $env:QUERY_URL } else { "http://localhost:8081" }
$AlertUrl = if ($env:ALERT_URL) { $env:ALERT_URL } else { "http://localhost:8082" }
$FrontendUrl = if ($env:FRONTEND_URL) { $env:FRONTEND_URL } else { "http://localhost:3000" }

$RunId = "$([DateTimeOffset]::UtcNow.ToUnixTimeSeconds())-$(Get-Random -Maximum 9999)"
$EmailA = "smoke-a-$RunId@observr.test"
$EmailB = "smoke-b-$RunId@observr.test"
$Password = "SmokePass123!"

function Wait-Health($Url, $Name) {
    for ($i = 0; $i -lt 30; $i++) {
        try {
            $resp = Invoke-WebRequest -Uri $Url -UseBasicParsing -TimeoutSec 5
            if ($resp.StatusCode -eq 200) {
                Write-Host "[SMOKE] $Name healthy ($Url)" -ForegroundColor Green
                return
            }
        } catch {}
        Start-Sleep -Seconds 2
    }
    throw "$Name did not become healthy at $Url"
}

Write-Host "[SMOKE] 1. Checking service health..." -ForegroundColor Cyan
Wait-Health "$IngestUrl/health" "ingestion-service"
Wait-Health "$QueryUrl/health" "query-service"
Wait-Health "$AlertUrl/health" "alert-service"
Wait-Health "$FrontendUrl" "frontend"

Write-Host "[SMOKE] 2. Registering Org A and Org B..." -ForegroundColor Cyan
$regA = Invoke-RestMethod -Uri "$QueryUrl/api/v1/auth/register" -Method Post -ContentType "application/json" -Body (@{
    org_name = "Smoke Org A $RunId"
    email = $EmailA
    password = $Password
    full_name = "Smoke Admin A"
    tier = "premium"
} | ConvertTo-Json)

if ($regA.user.organization.tier -ne "basic") {
    throw "Expected forced basic tier on self-registration, got $($regA.user.organization.tier)"
}

$tokenA = $regA.token
$apiKeyA = $regA.user.organization.api_key

$regB = Invoke-RestMethod -Uri "$QueryUrl/api/v1/auth/register" -Method Post -ContentType "application/json" -Body (@{
    org_name = "Smoke Org B $RunId"
    email = $EmailB
    password = $Password
    full_name = "Smoke Admin B"
} | ConvertTo-Json)
$tokenB = $regB.token

Write-Host "[SMOKE] 3. Ingesting metrics for Org A..." -ForegroundColor Cyan
$nowNs = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds() * 1000000
for ($i = 0; $i -lt 3; $i++) {
    $ingestResp = Invoke-WebRequest -Uri "$IngestUrl/api/v1/ingest" -Method Post `
        -Headers @{ "X-Observer-API-Key" = $apiKeyA } `
        -ContentType "application/json" `
        -UseBasicParsing `
        -Body (@{
            service = "smoke-api"
            environment = "production"
            timestamp = $nowNs
            latency_ms = 35.5
            http = @{ method = "GET"; route = "/api/orders/:id"; status_code = 200 }
            error = @{ is_error = $false }
        } | ConvertTo-Json)
    if ($ingestResp.StatusCode -ne 202) { throw "Expected 202 Accepted" }
}

Write-Host "[SMOKE] 4. Waiting for Worker -> ClickHouse -> Query pipeline..." -ForegroundColor Cyan
$found = $false
for ($i = 0; $i -lt 30; $i++) {
    try {
        $ov = Invoke-RestMethod -Uri "$FrontendUrl/api/overview" -Headers @{ Authorization = "Bearer $tokenA" }
        if ($ov.data.total_requests -ge 3) {
            Write-Host "[SMOKE] Pipeline verified: total_requests=$($ov.data.total_requests)" -ForegroundColor Green
            $found = $true
            break
        }
    } catch {}
    Start-Sleep -Seconds 2
}
if (-not $found) { throw "Metrics did not appear within 60s" }

Write-Host "[SMOKE] 5. Verifying Org B isolation..." -ForegroundColor Cyan
$ovB = Invoke-RestMethod -Uri "$QueryUrl/api/overview" -Headers @{ Authorization = "Bearer $tokenB" }
if ($ovB.data.total_requests -ne 0) {
    throw "Isolation failed: Org B saw $($ovB.data.total_requests) requests"
}

Write-Host "[SMOKE] 6. Verifying Alert CRUD & isolation..." -ForegroundColor Cyan
$alertA = Invoke-RestMethod -Uri "$FrontendUrl/api/v1/alerts" -Method Post `
    -Headers @{ Authorization = "Bearer $tokenA" } `
    -ContentType "application/json" `
    -Body (@{ name = "Smoke Latency"; query = "LATENCY_HIGH"; threshold = 500; duration = "5m"; email = $EmailA } | ConvertTo-Json)

$alertsB = Invoke-RestMethod -Uri "$FrontendUrl/api/v1/alerts" -Headers @{ Authorization = "Bearer $tokenB" }
if ($alertsB.Count -ne 0) { throw "Alert isolation failed" }

Invoke-RestMethod -Uri "$FrontendUrl/api/v1/alerts/$($alertA.id)" -Method Delete -Headers @{ Authorization = "Bearer $tokenA" } | Out-Null

Write-Host "[SMOKE] All smoke tests passed!" -ForegroundColor Green
