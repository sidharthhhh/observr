# PowerShell Script to Generate Test Data for Observer Platform

$ErrorActionPreference = "Stop"

Write-Host "🧪 Generating Test Data for Observer Platform" -ForegroundColor Cyan
Write-Host "=============================================" -ForegroundColor Cyan
Write-Host ""

$ingestUrl = "http://localhost:8080/api/v1/ingest"
$apiKey = "dev_api_key_insecure_change_in_production"

$services = @("user-service", "order-service", "payment-service", "notification-service")
$environments = @("production", "staging")
$methods = @("GET", "POST", "PUT", "DELETE")
$routes = @(
    "/api/users/:id",
    "/api/users",
    "/api/orders/:id",
    "/api/orders",
    "/api/payments/:id",
    "/api/payments/process",
    "/api/notifications/send"
)

$count = 1000
$successCount = 0
$errorCount = 0

Write-Host "Sending $count test metrics..." -ForegroundColor Yellow
Write-Host ""

for ($i = 1; $i -le $count; $i++) {
    # Random values
    $service = $services | Get-Random
    $environment = $environments | Get-Random
    $method = $methods | Get-Random
    $route = $routes | Get-Random
    
    # Random latency (20-500ms, with some outliers)
    $latency = if ((Get-Random -Maximum 100) -lt 10) {
        Get-Random -Minimum 500 -Maximum 2000  # 10% slow requests
    }
    else {
        Get-Random -Minimum 20 -Maximum 500
    }
    
    # Random status code (95% success)
    $statusCode = if ((Get-Random -Maximum 100) -lt 95) {
        200
    }
    else {
        @(400, 404, 500, 503) | Get-Random
    }
    
    $isError = $statusCode -ge 400
    
    $body = @{
        service     = $service
        environment = $environment
        timestamp   = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
        latency_ms  = [double]$latency
        http        = @{
            method      = $method
            route       = $route
            status_code = $statusCode
        }
        error       = @{
            is_error    = $isError
            error_class = if ($isError) { "HTTP_ERROR" } else { "" }
        }
    } | ConvertTo-Json -Compress
    
    try {
        $response = Invoke-RestMethod -Uri $ingestUrl `
            -Method POST `
            -Headers @{
            "Content-Type"       = "application/json"
            "X-Observer-API-Key" = $apiKey
        } `
            -Body $body `
            -TimeoutSec 5
        
        $successCount++
        
        if ($i % 100 -eq 0) {
            Write-Host "  Sent $i/$count metrics..." -ForegroundColor Green
        }
    }
    catch {
        $errorCount++
        if ($errorCount -eq 1) {
            Write-Host "  Warning: Failed to send metric. Continuing..." -ForegroundColor Yellow
        }
    }
    
    # Small delay to avoid overwhelming the service
    Start-Sleep -Milliseconds 10
}

Write-Host ""
Write-Host "=============================================" -ForegroundColor Cyan
Write-Host "✅ Test data generation complete!" -ForegroundColor Green
Write-Host "=============================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Summary:" -ForegroundColor Yellow
Write-Host "  Successfully sent: $successCount metrics" -ForegroundColor Green
Write-Host "  Failed: $errorCount metrics" -ForegroundColor Red
Write-Host ""
Write-Host "View the data at: http://localhost:3000" -ForegroundColor White
Write-Host ""
Write-Host "Note: It may take a few seconds for data to appear in the dashboard" -ForegroundColor Gray
Write-Host "due to the batch processing interval (default: 1 second)"
Write-Host ""
