# Helm Values for Observability Stack

This directory contains Helm values files for the local observability stack.

## Prerequisites

Add required Helm repositories:

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo add altinity https://altinity.github.io/helm-charts
helm repo add open-telemetry https://open-telemetry.github.io/opentelemetry-helm-charts
helm repo update
```

## Installation Order

### 1. Create Namespaces

```bash
kubectl create namespace monitoring
kubectl create namespace observability
```

### 2. Install Prometheus + Grafana

```bash
helm install prometheus prometheus-community/kube-prometheus-stack \
  --namespace monitoring \
  -f helm/prometheus/values.yaml
```

### 3. Install ClickHouse (Altinity Operator)

```bash
helm install clickhouse altinity/clickhouse \
  --namespace monitoring \
  -f helm/clickhouse/values.yaml
```

Then create the observability database:

```bash
kubectl -n monitoring exec chi-clickhouse-clickhouse-0-0-0 -- \
  clickhouse-client -q "CREATE DATABASE IF NOT EXISTS observability"
```

Create NodePort service for external access:

```bash
kubectl apply -f k8s/clickhouse-nodeport.yaml
```

### 4. Install OpenTelemetry Collector

```bash
helm install otel-collector open-telemetry/opentelemetry-collector \
  --namespace observability \
  -f helm/otel-collector/values.yaml
```

## Access URLs

| Service    | URL                    | Credentials           |
|------------|------------------------|-----------------------|
| Grafana    | http://localhost:30080 | admin / admin123      |
| Prometheus | http://localhost:30090 | -                     |
| ClickHouse | http://localhost:31000 | default (no password) |

## Upgrade Commands

```bash
# Prometheus
helm upgrade prometheus prometheus-community/kube-prometheus-stack -n monitoring -f helm/prometheus/values.yaml

# ClickHouse
helm upgrade clickhouse altinity/clickhouse -n monitoring -f helm/clickhouse/values.yaml

# OTel Collector
helm upgrade otel-collector open-telemetry/opentelemetry-collector -n observability -f helm/otel-collector/values.yaml
```

## Uninstall Commands

```bash
helm uninstall otel-collector -n observability
helm uninstall clickhouse -n monitoring
helm uninstall prometheus -n monitoring
kubectl delete -f k8s/clickhouse-nodeport.yaml
```
