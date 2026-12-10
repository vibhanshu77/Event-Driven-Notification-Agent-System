#!/bin/bash
# 11 azure-deployment.sh

# Load variables
source "$(dirname "${BASH_SOURCE[0]}")/1 setup-variables.sh"

# Load .env.local to get all the connection strings and API keys easily
set -a
source "$PROJECT_ROOT/.env.local"
set +a

echo "🚀 Starting Azure Deployment for $PROJECT_PREFIX"

# 1. Build and push image to ACR
echo "📦 Building and pushing image to Azure Container Registry ($CONTAINER_REGISTRY)..."
# Get login server
ACR_LOGIN_SERVER=$(az acr show --name "$CONTAINER_REGISTRY" --resource-group "$RESOURCE_GROUP" --query loginServer --output tsv)
IMAGE_NAME="${CONTAINER_REGISTRY}.azurecr.io/notification-agent:latest"

echo "Login Server : $ACR_LOGIN_SERVER"
echo "Image Name: $IMAGE_NAME"

echo "🔐 Logging into Azure Container Registry..."
az acr login --name "$CONTAINER_REGISTRY"

echo "🔨 Building image locally..."
docker build -t "$IMAGE_NAME" .

echo "☁️ Pushing image to Azure Container Registry..."
docker push "$IMAGE_NAME"

echo "✅ Image pushed to ACR: $IMAGE_NAME"

# ACI Deployment moved to 12 container-instance.sh
