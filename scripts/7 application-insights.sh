#!/bin/bash
# application-insights-setup.sh

# Create Log Analytics Workspace first
LOG_WORKSPACE="${PROJECT_PREFIX}logs${ENVIRONMENT}"
 
az monitor log-analytics workspace create \
  --resource-group $RESOURCE_GROUP \
  --workspace-name $LOG_WORKSPACE \
  --location $LOCATION
 
# Get Workspace ID
WORKSPACE_ID=$(az monitor log-analytics workspace show \
  --resource-group $RESOURCE_GROUP \
  --workspace-name $LOG_WORKSPACE \
  --query id \
  --output tsv)
 
# Create Application Insights
az monitor app-insights component create \
  --app $APP_INSIGHTS_NAME \
  --location $LOCATION \
  --resource-group $RESOURCE_GROUP \
  --workspace $WORKSPACE_ID
 
# Get Instrumentation Key
APP_INSIGHTS_KEY=$(az monitor app-insights component show \
  --app $APP_INSIGHTS_NAME \
  --resource-group $RESOURCE_GROUP \
  --query instrumentationKey \
  --output tsv)
 
# Store in Key Vault
az keyvault secret set \
  --vault-name $KEY_VAULT_NAME \
  --name "AppInsightsKey" \
  --value "$APP_INSIGHTS_KEY"
 
echo "✅ Application Insights created: $APP_INSIGHTS_NAME"

export LOG_WORKSPACE
export APP_INSIGHTS_KEY
export WORKSPACE_ID