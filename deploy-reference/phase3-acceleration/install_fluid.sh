#!/bin/bash
set -e

# Add Fluid Helm Repository
echo "Adding Fluid Helm Repository..."
helm repo add fluid https://fluid-cloudnative.github.io/charts
helm repo update

# Install Fluid
echo "Installing Fluid..."
# Fluid is typically installed in 'fluid-system' namespace
helm upgrade --install fluid fluid/fluid \
    --namespace fluid-system \
    --create-namespace \
    --wait

echo "Fluid installed successfully."
