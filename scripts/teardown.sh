#!/bin/bash
echo "=== Tearing down Observability Stack ==="

kind delete cluster --name observability

echo "Cluster deleted"
