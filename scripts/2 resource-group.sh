#!/bin/bash
# resource-group-setup.sh

az group create \
  --name $RESOURCE_GROUP \
  --location $LOCATION \
  --tags Environment=$ENVIRONMENT Project="NotificationAgent" Owner="MentorshipPOC"
 
echo "✅ Resource Group created: $RESOURCE_GROUP"
