#!/bin/bash
set -e

SERVICE="mas-webhook-svc"
NAMESPACE="kube-system"
SECRET="mas-webhook-certs"

# 1. Generate keys
echo "Generating certs..."
cat > csr.conf <<EOF
[req]
req_extensions = v3_req
distinguished_name = req_distinguished_name
[req_distinguished_name]
[ v3_req ]
basicConstraints = CA:FALSE
keyUsage = nonRepudiation, digitalSignature, keyEncipherment
extendedKeyUsage = serverAuth
subjectAltName = @alt_names
[alt_names]
DNS.1 = ${SERVICE}
DNS.2 = ${SERVICE}.${NAMESPACE}
DNS.3 = ${SERVICE}.${NAMESPACE}.svc
EOF

openssl genrsa -out tls.key 2048
openssl req -new -key tls.key -out tls.csr -subj "/CN=${SERVICE}.${NAMESPACE}.svc" -config csr.conf
openssl x509 -req -in tls.csr -signkey tls.key -out tls.crt -days 365 -extensions v3_req -extfile csr.conf

# 2. Create Secret
echo "Creating secret..."
kubectl delete secret ${SECRET} -n ${NAMESPACE} --ignore-not-found
kubectl create secret tls ${SECRET} \
    --cert=tls.crt \
    --key=tls.key \
    -n ${NAMESPACE}

# 3. Patch CA Bundle
echo "Patching CA Bundle..."
CA_BUNDLE=$(cat tls.crt | base64 | tr -d '\n')
sed "s/\${CA_BUNDLE}/${CA_BUNDLE}/g" deploy/manifests/webhook-config.yaml | kubectl apply -f -

# Cleanup
rm tls.key tls.csr tls.crt
echo "Webhook deployed successfully!"
