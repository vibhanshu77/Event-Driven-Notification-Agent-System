#!/bin/bash
# verify-infrastructure.sh
 
echo "🔍 Verifying infrastructure..."
 
# Check Resource Group
echo "Checking Resource Group..."
az group show --name $RESOURCE_GROUP --query "properties.provisioningState" -o tsv
 
# Check Service Bus
echo "Checking Service Bus..."
az servicebus namespace show --name $SERVICE_BUS_NAMESPACE --resource-group $RESOURCE_GROUP --query "status" -o tsv
 
# Check PostgreSQL
echo "Checking PostgreSQL..."
az postgres flexible-server show --name $POSTGRES_SERVER --resource-group $RESOURCE_GROUP --query "state" -o tsv
 
# Check Container Registry
echo "Checking Container Registry..."
az acr show --name $CONTAINER_REGISTRY --resource-group $RESOURCE_GROUP --query "provisioningState" -o tsv
 
# Check Key Vault
echo "Checking Key Vault..."
az keyvault show --name $KEY_VAULT_NAME --resource-group $RESOURCE_GROUP --query "properties.provisioningState" -o tsv
 
# Test Database Connection
echo "Testing PostgreSQL connection..."
psql "$POSTGRES_CONN" -c "SELECT version();"
 

echo "✅ Verification complete!"

