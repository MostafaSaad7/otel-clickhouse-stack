# Local Testing Setup

This folder contains configurations for testing Argo CD with local files instead of a Git repository.

## Setup Steps

### 1. Create Kind cluster with local mount

```powershell
# From project root directory
kind create cluster --name observability --config argocd/local-testing/kind-config-local.yaml
```

### 2. Install Argo CD

```powershell
kubectl create namespace argocd
kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
```

### 3. Patch repo-server to access local files

```powershell
kubectl patch deployment argocd-repo-server -n argocd --patch-file argocd/local-testing/repo-server-patch.yaml
```

### 4. Apply local app-of-apps

```powershell
kubectl apply -f argocd/local-testing/app-of-apps-local.yaml
```

## Important Notes

- Changes to local files are NOT automatically synced by Argo CD
- You need to manually trigger a refresh in Argo CD UI or CLI after making changes
- This setup is for testing only - use Git repository for production

## Refresh after local changes

```powershell
argocd app refresh observability-stack --hard
```

Or via kubectl:

```powershell
kubectl patch application observability-stack -n argocd --type merge -p '{"metadata":{"annotations":{"argocd.argoproj.io/refresh":"hard"}}}'
```
