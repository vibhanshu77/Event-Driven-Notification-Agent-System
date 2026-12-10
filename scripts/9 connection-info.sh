#!/bin/bash
# connection-info-setup.sh

# Create infrastructure summary
cat > infrastructure-summary.txt <<EOF
========================================
NOTIFICATION AGENT POC - INFRASTRUCTURE
========================================
 
Resource Group: $RESOURCE_GROUP
Location: $LOCATION
 
--- AZURE SERVICE BUS ---
Namespace: $SERVICE_BUS_NAMESPACE
Queue: $SERVICE_BUS_QUEUE
Connection String: [Stored in Key Vault]
 
--- POSTGRESQL DATABASE ---
Server: $POSTGRES_SERVER
Database: $POSTGRES_DB
Admin User: $POSTGRES_ADMIN
Host: $POSTGRES_HOST
Connection: [Stored in Key Vault]
 
--- CONTAINER REGISTRY ---
Registry: $CONTAINER_REGISTRY
Login Server: $ACR_LOGIN_SERVER
Username: $ACR_USERNAME
 
--- KEY VAULT ---
Vault Name: $KEY_VAULT_NAME
URL: https://${KEY_VAULT_NAME}.vault.azure.net/
 
--- APPLICATION INSIGHTS ---
Name: $APP_INSIGHTS_NAME
Instrumentation Key: [Stored in Key Vault]
 
--- GRPC AUTH ---
Auth Token: [Stored in Key Vault]
 
========================================
NEXT STEPS:
1. Sign up for SendGrid (https://signup.sendgrid.com/)
2. Sign up for Twilio trial (https://www.twilio.com/try-twilio)
3. Update API keys in Key Vault:
   az keyvault secret set --vault-name $KEY_VAULT_NAME --name "SendGridApiKey" --value "YOUR_KEY"
4. Configure API credentials in .env before provisioning
5. Test database connection
========================================
EOF
 
cat infrastructure-summary.txt
 
echo "✅ Infrastructure setup complete!"
echo "📄 Summary saved to: infrastructure-summary.txt"