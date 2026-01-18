#!/bin/bash
set -e

# Add Volcano Helm Repository
echo "Adding Volcano Helm Repository..."
helm repo add volcano-sh https://volcano-sh.github.io/charts
helm repo update

# Install Volcano
echo "Installing Volcano Scheduler..."
# We install into 'volcano-system' namespace
helm upgrade --install volcano volcano-sh/volcano \
    --namespace volcano-system \
    --create-namespace \
    --wait

echo "Volcano installed successfully."
