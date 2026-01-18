#!/bin/bash
set -e

# Install LeaderWorkerSet
# Currently LWS installs via direct manifest or OCI helm chart. 
# We will use the official manifest for simplicity if helm isn't strictly required, 
# but user asked for standard practices. The search result says "install a released version ... using ... Helm commands".
# Let's use the OCI Helm install method.

LWS_VERSION="v0.3.0" # Example version, check for latest if needed

echo "Installing LeaderWorkerSet (LWS) $LWS_VERSION ..."
kubectl apply --server-side -f https://github.com/kubernetes-sigs/lws/releases/download/$LWS_VERSION/manifests.yaml

echo "LeaderWorkerSet installed successfully."
