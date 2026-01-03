#!/bin/bash
set -e

echo "=== Observability Stack Setup ==="

echo -e "\nChecking prerequisites..."
missing=""
command -v docker >/dev/null 2>&1 || missing="$missing docker"
command -v kubectl >/dev/null 2>&1 || missing="$missing kubectl"
command -v kind >/dev/null 2>&1 || missing="$missing kind"
command -v helm >/dev/null 2>&1 || missing="$missing helm"

if [ -n "$missing" ]; then
    echo "Missing:$missing"
    echo "Please install the missing tools and try again"
    exit 1
fi
echo "All prerequisites installed"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"

mkdir -p "$ROOT_DIR/otelcol-storage"

echo -e "\nCreating Kind cluster..."
cd "$ROOT_DIR"
kind create cluster --name observability --config k8s/kind-config.yaml

echo -e "\nAdding Helm repositories..."
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo add altinity https://altinity.github.io/helm-charts
helm repo add open-telemetry https://open-telemetry.github.io/opentelemetry-helm-charts
helm repo add argo https://argoproj.github.io/argo-helm
helm repo update

echo -e "\nCreating namespaces..."
kubectl create namespace monitoring --dry-run=client -o yaml | kubectl apply -f -
kubectl create namespace observability --dry-run=client -o yaml | kubectl apply -f -
kubectl create namespace argocd --dry-run=client -o yaml | kubectl apply -f -

echo -e "\nInstalling Prometheus + Grafana..."
helm install prometheus prometheus-community/kube-prometheus-stack -n monitoring -f helm/prometheus/values.yaml --wait

echo -e "\nInstalling ClickHouse..."
helm install clickhouse altinity/clickhouse -n monitoring -f helm/clickhouse/values.yaml --wait

echo -e "\nWaiting for ClickHouse to be ready..."
kubectl wait --for=condition=ready pod -l clickhouse.altinity.com/chi=clickhouse -n monitoring --timeout=300s

echo -e "\nConfiguring ClickHouse..."
CH_POD=$(kubectl get pods -n monitoring -l clickhouse.altinity.com/chi=clickhouse -o jsonpath='{.items[0].metadata.name}')
kubectl exec -n monitoring $CH_POD -- clickhouse-client -q "CREATE USER IF NOT EXISTS otel IDENTIFIED BY 'otel123'"
kubectl exec -n monitoring $CH_POD -- clickhouse-client -q "CREATE DATABASE IF NOT EXISTS observability"
kubectl exec -n monitoring $CH_POD -- clickhouse-client -q "GRANT ALL ON observability.* TO otel"

echo -e "\nInstalling OpenTelemetry Collector..."
helm install otel-collector open-telemetry/opentelemetry-collector -n observability -f helm/otel-collector/values.yaml --wait

echo -e "\nInstalling Argo CD..."
helm install argocd argo/argo-cd -n argocd -f helm/argocd/values.yaml --wait

echo -e "\nDeploying Go applications..."
helm install go-service helm/go-service -n default --wait

ARGO_PASSWORD=$(kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d)

echo -e "\n=== Setup Complete ==="
echo -e "\nAccess URLs:"
echo "  Grafana:    http://localhost:30080  (admin / admin123)"
echo "  Prometheus: http://localhost:30090"
echo "  Argo CD:    http://localhost:30082  (admin / $ARGO_PASSWORD)"
echo -e "\nNote: Argo CD requires port-forward: kubectl port-forward svc/argocd-server -n argocd 30082:80"
