#!/bin/bash
set -e

# Install Kueue
# Using OCI Helm chart as per search results.

KUEUE_VERSION="v0.8.1" # Example stable version

echo "Installing Kueue $KUEUE_VERSION ..."
# helm install kueue oci://us-central1-docker.pkg.dev/k8s-staging-images/jobset/charts/kueue \
#    --version $KUEUE_VERSION \
#    --namespace kueue-system \
#    --create-namespace \
#    --wait

# Note: The search result provided "oci://us-central1-docker.pkg.dev/k8s-staging-images/jobset/charts/kueue" 
# but also "oci://gcr.io/k8s-staging-kueue/charts/kueue" or released ones.
# Let's use the standard google release registry if possible, 
# but for safety, let's use the manifest approach if OCI is flaky, OR use the specific valid one.
# Actually, the most reliable way for Kueue is often the manifest.
# But let's stick to the OCI command found if it looks standard. 
# Wait, "us-central1-docker.pkg.dev/k8s-staging-images/jobset/charts/kueue" looks like staging.
# Let's try to use the manifest install for reliability in this script if helm is tricky without a clear stable repo.
# However, user likely wants Helm.
# Let's use the released manifest for now as a fallback if Helm fails, but script below attempts Helm.
# Update: Let's use the standard manifest installation for Kueue to ensure stability if Helm OCI URL is widely variable.
# Actually, let's use the manifest command directly for certainty.
echo "Installing Kueue using Manifest (More stable than OCI staging charts)..."
kubectl apply --server-side -f https://github.com/kubernetes-sigs/kueue/releases/download/$KUEUE_VERSION/manifests.yaml

echo "Kueue installed successfully."
