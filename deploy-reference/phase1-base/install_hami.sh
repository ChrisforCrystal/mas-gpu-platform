#!/bin/bash
set -e

# Add Hami Helm Repository
echo "Adding Hami Helm Repository..."
helm repo add hami-charts https://project-hami.github.io/HAMi/
helm repo update

# Install Hami
echo "Installing Project Hami..."
# We install into 'hami-system' namespace
# Note: You may need to customize values.yaml for specific GPU configs (MIG, etc)
helm upgrade --install hami hami-charts/hami \
    --namespace hami-system \
    --create-namespace \
    --set "scheduler.kubeScheduler.imageTag=v1.28.0" \
    --wait

echo "Hami installed successfully."
