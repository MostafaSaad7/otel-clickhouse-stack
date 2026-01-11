# Observability Stack with OpenTelemetry and ClickHouse

A complete local observability stack for collecting, storing, and visualizing traces and logs using OpenTelemetry, ClickHouse, Grafana, and Argo CD.

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Components](#components)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Access URLs](#access-urls)
- [Configuration](#configuration)
- [Screenshots](#screenshots)
- [High Load Configuration](#high-load-configuration)
- [Cleanup](#cleanup)

## Overview

This project demonstrates a production-grade observability setup running locally on Kubernetes (Kind). It includes:

- Distributed tracing with automatic trace propagation between services
- Structured logging with trace correlation
- Long-term storage in ClickHouse for cost-effective data retention
- Pre-configured Grafana dashboards for visualization
- GitOps deployment with Argo CD

## Architecture
<img width="1584" height="366" alt="image" src="https://github.com/user-attachments/assets/c4247e6a-a929-459a-8ae3-473be9f7b4eb" />


## Components

| Component | Version | Purpose |
|-----------|---------|---------|
| Kind | Latest | Local Kubernetes cluster |
| OpenTelemetry Collector | Latest | Telemetry collection and processing |
| ClickHouse | 25.3.x (Altinity) | Traces and logs storage |
| Grafana | Latest | Visualization and dashboards |
| Prometheus | Latest | Metrics collection |
| Argo CD | 3.2.x | GitOps continuous deployment |
| Go Services | 1.24 | Demo microservices with OTel instrumentation |

## Prerequisites

- Docker Desktop
- kubectl
- Kind
- Helm

### Installation (Windows)

```powershell
winget install Docker.DockerDesktop
winget install Kubernetes.kubectl
winget install Kubernetes.kind
winget install Helm.Helm
```

### Installation (macOS)

```bash
brew install docker kubectl kind helm
```

### Installation (Linux)

```bash
# Docker
curl -fsSL https://get.docker.com | sh

# kubectl
curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
sudo install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl

# Kind
curl -Lo ./kind https://kind.sigs.k8s.io/dl/latest/kind-linux-amd64
sudo install -o root -g root -m 0755 kind /usr/local/bin/kind

# Helm
curl https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash
```

## Quick Start

### Windows

```powershell
.\scripts\setup.ps1
```

### Linux / macOS

```bash
chmod +x scripts/setup.sh
./scripts/setup.sh
```

The setup script will:

1. Create a Kind cluster with required port mappings
2. Install Prometheus and Grafana
3. Install ClickHouse and configure the observability database
4. Install OpenTelemetry Collector
5. Install Argo CD
6. Deploy the Go demo applications

Setup takes approximately 5-10 minutes depending on your internet connection.

## Access URLs

| Service | URL | Credentials |
|---------|-----|-------------|
| Grafana | http://localhost:30080 | admin / admin123 |
| Prometheus | http://localhost:30090 | - |
| Argo CD | http://localhost:30082 | admin / (see below) |

### Argo CD Password

The Argo CD admin password is auto-generated. Retrieve it with:

```bash
kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d
```

### Argo CD Port Forward

If port 30082 is not accessible, use port-forward:

```bash
kubectl port-forward svc/argocd-server -n argocd 30082:80
```


## Configuration

### OpenTelemetry Collector

The collector is deployed as a DaemonSet and configured to:

- Receive traces via OTLP (gRPC on port 4317, HTTP on port 4318)
- Collect container logs using the filelog receiver
- Parse JSON structured logs and extract trace correlation IDs
- Export to ClickHouse with LZ4 compression

Configuration file: `helm/otel-collector/values.yaml`

### ClickHouse

ClickHouse stores observability data in the `observability` database with two tables:

- `otel_traces` - Distributed traces
- `otel_logs` - Application logs

Data retention is set to 1 year (8760 hours).

Configuration file: `helm/clickhouse/values.yaml`

### Grafana

Grafana is pre-configured with:

- ClickHouse datasource connected to the observability database
- Prometheus datasource for metrics

Configuration file: `helm/prometheus/values.yaml`

### Go Services

The demo applications (app-a and app-b) demonstrate:

- Distributed tracing with automatic context propagation
- Structured JSON logging with trace correlation
- HTTP client instrumentation
- Cross-service communication

Environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| OTEL_SERVICE_NAME | Service name for traces | app-a |
| OTEL_EXPORTER_OTLP_ENDPOINT | OTel Collector endpoint | localhost:4317 |
| TARGET_HOST | Target service URL | http://app-b:3000 |

## Screenshots

Please check https://github.com/MostafaSaad7/otel-clickhouse-stack/tree/main/docs/images


## High Load Configuration

Gateway architecture:
<img width="386" height="689" alt="image" src="https://github.com/user-attachments/assets/3b6848c5-42f2-4361-bd2d-9607e95187cd" />



Configuration files are provided:

- `helm/otel-agent/values.yaml` - Lightweight DaemonSet agent
- `helm/otel-gateway/values.yaml` - Scalable gateway with autoscaling

Deploy the gateway architecture:

```bash
# Install Gateway
helm install otel-gateway open-telemetry/opentelemetry-collector \
  -n observability -f helm/otel-gateway/values.yaml

# Install Agent (replaces standard collector)
helm install otel-agent open-telemetry/opentelemetry-collector \
  -n observability -f helm/otel-agent/values.yaml
```

## Cleanup

### Windows

```powershell
.\scripts\teardown.ps1
```

### Linux / macOS

```bash
./scripts/teardown.sh
```

This will delete the Kind cluster and all associated resources.

## References

- https://clickhouse.com/blog/building-a-logging-platform-with-clickhouse-and-saving-millions-over-datadog#schema (Must read)
- [Ref Artricle Important](https://dev.to/alex_yurchenko_c2d664c0a/building-a-local-observability-stack-a-journey-with-opentelemetry-clickhouse-and-grafana-46lp#step-2-deploying-prometheus-and-grafana)
- [Grafana ClickHouse Plugin](https://grafana.com/grafana/plugins/grafana-clickhouse-datasource/)
- https://clickhouse.com/blog/scaling-observability-beyond-100pb-wide-events-replacing-otel
- https://www.youtube.com/watch?v=0bpr0xzhpjY
- 
- https://clickhouse.com/resources/engineering/datadog-alternatives

