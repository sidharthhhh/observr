# Build Helper Script - Builds all backend services

$ErrorActionPreference = "Stop"

Write-Host "Building Observer Backend Services" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

$services = @("ingestion-service", "worker-service", "query-service")
$success = @()
$failed = @()

foreach ($service in $services) {
    Write-Host "Building $service..." -ForegroundColor Yellow
    
    Push-Location "backend\$service"
    
    try {
        # Download dependencies
        go mod tidy 2>$null
        go mod download 2>$null
        
        # Build
        go build -o "$service.exe" ./cmd/main.go
        
        if (Test-Path "$service.exe") {
            Write-Host "  SUCCESS: $service built successfully" -ForegroundColor Green
            $success += $service
        }
        else {
            Write-Host "  FAILED: $service build failed" -ForegroundColor Red
            $failed += $service
        }
    }
    catch {
        Write-Host "  ERROR building $service : $_" -ForegroundColor Red
        $failed += $service
    }
    finally {
        Pop-Location
    }
}

Write-Host ""
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "Build Summary" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Success: $($success.Count)" -ForegroundColor Green
foreach ($s in $success) {
    Write-Host "   - $s" -ForegroundColor Green
}

if ($failed.Count -gt 0) {
    Write-Host ""
    Write-Host "Failed: $($failed.Count)" -ForegroundColor Red
    foreach ($f in $failed) {
        Write-Host "   - $f" -ForegroundColor Red
    }
}

Write-Host ""
if ($success.Count -eq $services.Count) {
    Write-Host "All services built successfully!" -ForegroundColor Green
    Write-Host ""
    Write-Host "To run services, see documentation/SIMPLE_SETUP.md Step 3" -ForegroundColor White
}
else {
    Write-Host "Some builds failed. Check errors above." -ForegroundColor Yellow
}
Write-Host ""
