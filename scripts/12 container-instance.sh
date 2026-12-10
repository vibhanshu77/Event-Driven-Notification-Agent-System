#!/bin/bash
# 12 container-instance.sh

# Load variables
source "$(dirname "${BASH_SOURCE[0]}")/1 setup-variables.sh"

# Load .env.local to get all the connection strings and API keys easily
set -a
source "$PROJECT_ROOT/.env.local"
set +a

echo "🚀 Deploying to Azure Container Instances ($CONTAINER_INSTANCE)..."

# Get login server
ACR_LOGIN_SERVER=$(az acr show --name "$CONTAINER_REGISTRY" --resource-group "$RESOURCE_GROUP" --query loginServer --output tsv)
IMAGE_NAME="${CONTAINER_REGISTRY}.azurecr.io/notification-agent:latest"

echo "Login Server : $ACR_LOGIN_SERVER"
echo "Image Name: $IMAGE_NAME"

# Get ACR Credentials for ACI
echo "🔑 Retrieving ACR Credentials..."
ACR_USERNAME=$(az acr credential show --name "$CONTAINER_REGISTRY" --resource-group "$RESOURCE_GROUP" --query username --output tsv)
ACR_PASSWORD=$(az acr credential show --name "$CONTAINER_REGISTRY" --resource-group "$RESOURCE_GROUP" --query passwords[0].value --output tsv)

az provider register --namespace Microsoft.ContainerInstance

az container create \
  --resource-group "$RESOURCE_GROUP" \
  --name "$CONTAINER_INSTANCE" \
  --image "$IMAGE_NAME" \
  --os-type Linux \
  --registry-login-server "$ACR_LOGIN_SERVER" \
  --registry-username "$ACR_USERNAME" \
  --registry-password "$ACR_PASSWORD" \
  --dns-name-label "${CONTAINER_INSTANCE}-dns" \
  --ports 50051 \
  --environment-variables \
    SERVICE_BUS_QUEUE="$SERVICE_BUS_QUEUE" \
    KEY_VAULT_NAME="$KEY_VAULT_NAME" \
    GRPC_PORT="50051" \
    ENVIRONMENT="production" \
  --secure-environment-variables \
    SERVICE_BUS_CONN="$SERVICE_BUS_CONN" \
    POSTGRES_CONN="$POSTGRES_CONN" \
    SENDGRID_API_KEY="$SENDGRID_API_KEY" \
    TWILIO_ACCOUNT_SID="$TWILIO_ACCOUNT_SID" \
    TWILIO_AUTH_TOKEN="$TWILIO_AUTH_TOKEN" \
    TWILIO_PHONE_NUMBER="$TWILIO_PHONE_NUMBER" \
    APP_INSIGHTS_KEY="$APP_INSIGHTS_KEY" \
  --restart-policy Always \
  --cpu 1 --memory 1.5

echo "✅ Container Instance created successfully!"

# Get FQDN and IP
FQDN=$(az container show --resource-group "$RESOURCE_GROUP" --name "$CONTAINER_INSTANCE" --query ipAddress.fqdn --output tsv)
IP=$(az container show --resource-group "$RESOURCE_GROUP" --name "$CONTAINER_INSTANCE" --query ipAddress.ip --output tsv)

echo "🌍 Agent is reachable at:"
echo "FQDN: $FQDN"
echo "IP: $IP"
echo "gRPC Port: 50051"
