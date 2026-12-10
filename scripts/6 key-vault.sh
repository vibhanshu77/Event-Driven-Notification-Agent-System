#!/bin/bash
# key-vault-setup.sh

# Register the provider before creating Key Vault resources.
az provider register \
  --namespace Microsoft.KeyVault \
  --wait

# Create Key Vault
az keyvault create \
  --name $KEY_VAULT_NAME \
  --resource-group $RESOURCE_GROUP \
  --location $LOCATION \
  --sku standard \
  --enable-rbac-authorization false
 
# Store secrets
: "${SERVICE_BUS_CONN:?Service Bus connection string is unavailable}"
: "${POSTGRES_CONN:?PostgreSQL connection string is unavailable}"
: "${SENDGRID_API_KEY:?Set SENDGRID_API_KEY in .env}"
: "${TWILIO_ACCOUNT_SID:?Set TWILIO_ACCOUNT_SID in .env}"
: "${TWILIO_AUTH_TOKEN:?Set TWILIO_AUTH_TOKEN in .env}"
: "${TWILIO_PHONE_NUMBER:?Set TWILIO_PHONE_NUMBER in .env}"

az keyvault secret set \
  --vault-name $KEY_VAULT_NAME \
  --name "ServiceBusConnectionString" \
  --value "$SERVICE_BUS_CONN" \
  --output none
 
az keyvault secret set \
  --vault-name $KEY_VAULT_NAME \
  --name "PostgresConnectionString" \
  --value "$POSTGRES_CONN" \
  --output none
 
az keyvault secret set \
  --vault-name $KEY_VAULT_NAME \
  --name "PostgresPassword" \
  --value "$POSTGRES_PASSWORD" \
  --output none
 
az keyvault secret set \
  --vault-name $KEY_VAULT_NAME \
  --name "SendGridApiKey" \
  --value "$SENDGRID_API_KEY" \
  --output none
 
az keyvault secret set \
  --vault-name $KEY_VAULT_NAME \
  --name "TwilioAccountSid" \
  --value "$TWILIO_ACCOUNT_SID" \
  --output none
 
az keyvault secret set \
  --vault-name $KEY_VAULT_NAME \
  --name "TwilioAuthToken" \
  --value "$TWILIO_AUTH_TOKEN" \
  --output none
 
az keyvault secret set \
  --vault-name $KEY_VAULT_NAME \
  --name "TwilioPhoneNumber" \
  --value "$TWILIO_PHONE_NUMBER" \
  --output none
 
# Generate and store gRPC auth tokens
GRPC_AUTH_TOKEN=$(openssl rand -hex 32)
az keyvault secret set \
  --vault-name $KEY_VAULT_NAME \
  --name "GrpcAuthToken" \
  --value "$GRPC_AUTH_TOKEN" \
  --output none
 
echo "✅ Key Vault created: $KEY_VAULT_NAME"
echo "gRPC auth token stored in Key Vault."

export GRPC_AUTH_TOKEN