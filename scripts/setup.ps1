$ErrorActionPreference = "Stop"

Write-Host "=== Observability Stack Setup ===" -ForegroundColor Cyan

Write-Host "`nChecking prerequisites..." -ForegroundColor Yellow

$missing = @()
if (!(Get-Command docker -ErrorAction SilentlyContinue)) { $missing += "docker" }
if (!(Get-Command kubectl -ErrorAction SilentlyContinue)) { $missing += "kubectl" }
if (!(Get-Command kind -ErrorAction SilentlyContinue)) { $missing += "kind" }
if (!(Get-Command helm -ErrorAction SilentlyContinue)) { $missing += "helm" }

if ($missing.Count -gt 0) {
    Write-Host "Missing: $($missing -join ', ')" -ForegroundColor Red
    Write-Host "Install with: winget install Docker.DockerDesktop Kubernetes.kubectl Kubernetes.kind Helm.Helm"
    exit 1
}
Write-Host "All prerequisites installed" -ForegroundColor Green

$storagePath = Join-Path $PSScriptRoot ".." "otelcol-storage"
if (!(Test-Path $storagePath)) {
    New-Item -ItemType Directory -Path $storagePath -Force | Out-Null
}

Write-Host "`nCreating Kind cluster..." -ForegroundColor Yellow
$kindConfig = Join-Path $PSScriptRoot ".." "k8s" "kind-config.yaml"
kind create cluster --name observability --config $kindConfig
if ($LASTEXITCODE -ne 0) { exit 1 }

Write-Host "`nAdding Helm repositories..." -ForegroundColor Yellow
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo add altinity https://altinity.github.io/helm-charts
helm repo add open-telemetry https://open-telemetry.github.io/opentelemetry-helm-charts
helm repo add argo https://argoproj.github.io/argo-helm
helm repo update

Write-Host "`nCreating namespaces..." -ForegroundColor Yellow
kubectl create namespace monitoring --dry-run=client -o yaml | kubectl apply -f -
kubectl create namespace observability --dry-run=client -o yaml | kubectl apply -f -
kubectl create namespace argocd --dry-run=client -o yaml | kubectl apply -f -

$helmDir = Join-Path $PSScriptRoot ".." "helm"

Write-Host "`nInstalling Prometheus + Grafana..." -ForegroundColor Yellow
helm install prometheus prometheus-community/kube-prometheus-stack -n monitoring -f "$helmDir/prometheus/values.yaml" --wait

Write-Host "`nInstalling ClickHouse..." -ForegroundColor Yellow
helm install clickhouse altinity/clickhouse -n monitoring -f "$helmDir/clickhouse/values.yaml" --wait

Write-Host "`nWaiting for ClickHouse to be ready..." -ForegroundColor Yellow
kubectl wait --for=condition=ready pod -l clickhouse.altinity.com/chi=clickhouse -n monitoring --timeout=300s

Write-Host "`nConfiguring ClickHouse..." -ForegroundColor Yellow
$chPod = kubectl get pods -n monitoring -l clickhouse.altinity.com/chi=clickhouse -o jsonpath='{.items[0].metadata.name}'
kubectl exec -n monitoring $chPod -- clickhouse-client -q "CREATE USER IF NOT EXISTS otel IDENTIFIED BY 'otel123'"
kubectl exec -n monitoring $chPod -- clickhouse-client -q "CREATE DATABASE IF NOT EXISTS observability"
kubectl exec -n monitoring $chPod -- clickhouse-client -q "GRANT ALL ON observability.* TO otel"

Write-Host "`nInstalling OpenTelemetry Collector..." -ForegroundColor Yellow
helm install otel-collector open-telemetry/opentelemetry-collector -n observability -f "$helmDir/otel-collector/values.yaml" --wait

Write-Host "`nInstalling Argo CD..." -ForegroundColor Yellow
helm install argocd argo/argo-cd -n argocd -f "$helmDir/argocd/values.yaml" --wait

Write-Host "`nDeploying Go applications..." -ForegroundColor Yellow
helm install go-service "$helmDir/go-service" -n default --wait

$argoPassword = kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}'
$argoPassword = [System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String($argoPassword))

Write-Host "`n=== Setup Complete ===" -ForegroundColor Green
Write-Host "`nAccess URLs:"
Write-Host "  Grafana:    http://localhost:30080  (admin / admin123)"
Write-Host "  Prometheus: http://localhost:30090"
Write-Host "  Argo CD:    http://localhost:30082  (admin / $argoPassword)"
Write-Host "`nNote: Argo CD requires port-forward: kubectl port-forward svc/argocd-server -n argocd 30082:80"
