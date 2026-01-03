Write-Host "=== Tearing down Observability Stack ===" -ForegroundColor Cyan

kind delete cluster --name observability

Write-Host "Cluster deleted" -ForegroundColor Green
