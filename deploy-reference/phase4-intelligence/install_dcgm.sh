#!/bin/bash
set -e

# Add Nvidia Helm Repository
echo "Adding Nvidia Helm Repository..."
helm repo add nvidia https://helm.ngc.nvidia.com/nvidia
helm repo update

# Install DCGM Exporter
echo "Installing DCGM Exporter..."
helm upgrade --install dcgm-exporter nvidia/dcgm-exporter \
    --namespace monitoring-system \
    --create-namespace \
    --wait

echo "DCGM Exporter installed successfully."
