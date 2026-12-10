#!/bin/bash
# service-bus-setup.sh

# Create Service Bus Namespace
az servicebus namespace create \
  --name $SERVICE_BUS_NAMESPACE \
  --resource-group $RESOURCE_GROUP \
  --location $LOCATION \
  --sku Standard
 
# Create Queue for notifications
az servicebus queue create \
  --name $SERVICE_BUS_QUEUE \
  --namespace-name $SERVICE_BUS_NAMESPACE \
  --resource-group $RESOURCE_GROUP \
  --max-size 1024 \
  --default-message-time-to-live P14D \
  --enable-dead-lettering-on-message-expiration true \
  --max-delivery-count 10
 
# Create Dead Letter Queue (automatically created, but we'll configure)
az servicebus queue create \
  --name "${SERVICE_BUS_QUEUE}-dlq" \
  --namespace-name $SERVICE_BUS_NAMESPACE \
  --resource-group $RESOURCE_GROUP \
  --max-size 1024
 
# Get Connection String
SERVICE_BUS_CONN=$(az servicebus namespace authorization-rule keys list \
  --namespace-name $SERVICE_BUS_NAMESPACE \
  --resource-group $RESOURCE_GROUP \
  --name RootManageSharedAccessKey \
  --query primaryConnectionString \
  --output tsv)
 
echo "✅ Service Bus created: $SERVICE_BUS_NAMESPACE"
echo "Service Bus connection string created and kept in the current shell."

export SERVICE_BUS_CONN