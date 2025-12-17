
$ErrorActionPreference = "SilentlyContinue"
Write-Host "Starting continuous traffic generation for Observer Dashboard test..."
Write-Host "Press Ctrl+C to stop"

$endpoints = @(
    "http://localhost:8081/health",
    "http://localhost:8081/api/overview",
    "http://localhost:8081/api/services?start=1h",
    "http://localhost:8081/api/routes?start=1h",
    "http://localhost:8081/api/slow-routes?start=1h"
)

while ($true) {
    # Pick a random endpoint
    $url = $endpoints[(Get-Random -Maximum $endpoints.Count)]
    
    # 10% chance to generate an error (404)
    if ((Get-Random -Maximum 100) -lt 10) {
        $url = "http://localhost:8081/api/force-error-$(Get-Random)"
        Write-Host "  -> Generating 404 Error: $url" -ForegroundColor Red
    }
    else {
        Write-Host "  -> Sending Request: $url" -ForegroundColor Green
    }

    try {
        $response = Invoke-WebRequest -Uri $url -Method Get -UseBasicParsing
    }
    catch {
        # Ignore errors, we want them for metrics
    }

    # Random sleep between 100ms and 1000ms to simulate variable traffic load
    Start-Sleep -Milliseconds (Get-Random -Minimum 100 -Maximum 1000)
}
