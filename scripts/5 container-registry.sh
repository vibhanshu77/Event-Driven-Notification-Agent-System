#!/bin/bash
# container-registry-setup.sh

# Create Container Registry
az acr create \
  --name "$CONTAINER_REGISTRY" \
  --resource-group "$RESOURCE_GROUP" \
  --location "$LOCATION" \
  --sku Basic \
  --admin-enabled true
 
# Get ACR credentials
ACR_USERNAME=$(az acr credential show \
  --name "$CONTAINER_REGISTRY" \
  --resource-group "$RESOURCE_GROUP" \
  --query username \
  --output tsv)
 
ACR_PASSWORD=$(az acr credential show \
  --name "$CONTAINER_REGISTRY" \
  --resource-group "$RESOURCE_GROUP" \
  --query passwords[0].value \
  --output tsv)
 
ACR_LOGIN_SERVER=$(az acr show \
  --name "$CONTAINER_REGISTRY" \
  --resource-group "$RESOURCE_GROUP" \
  --query loginServer \
  --output tsv)
 
echo "✅ Container Registry created: $CONTAINER_REGISTRY"
echo "Login Server: $ACR_LOGIN_SERVER"

export ACR_USERNAME
export ACR_PASSWORD
export ACR_LOGIN_SERVER

