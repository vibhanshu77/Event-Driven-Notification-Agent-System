#!/bin/bash
# 13 azure-dashboard.sh

source scripts/1\ setup-variables.sh

echo "📊 Creating Azure Application Insights Dashboard..."

# Verify Application Insights exists
APP_ID=$(az monitor app-insights component show --app $APP_INSIGHTS_NAME --resource-group $RESOURCE_GROUP --query appId --output tsv)

if [ -z "$APP_ID" ]; then
    echo "❌ Application Insights instance not found!"
    exit 1
fi

DASHBOARD_NAME="NotificationAgentDashboard"
DASHBOARD_JSON_FILE="dashboard.json"
SUBSCRIPTION_ID=$(az account show --query id --output tsv)

cat <<EOF > $DASHBOARD_JSON_FILE
{
  "lenses": [
    {
      "order": 0,
      "parts": [
        {
          "position": {
            "x": 0,
            "y": 0,
            "rowSpan": 4,
            "colSpan": 6
          },
          "metadata": {
            "inputs": [
              {
                "name": "resourceTypeMode",
                "isOptional": true
              },
              {
                "name": "ComponentId",
                "isOptional": true
              },
              {
                "name": "Scope",
                "value": {
                  "resourceIds": [
                    "/subscriptions/$SUBSCRIPTION_ID/resourceGroups/$RESOURCE_GROUP/providers/microsoft.insights/components/$APP_INSIGHTS_NAME"
                  ]
                },
                "isOptional": true
              },
              {
                "name": "PartId",
                "value": "7ab10526-7871-4878-8fc2-a39cdeef1ecf",
                "isOptional": true
              },
              {
                "name": "Version",
                "value": "1.0",
                "isOptional": true
              },
              {
                "name": "TimeRange",
                "value": "PT1H",
                "isOptional": true
              },
              {
                "name": "DashboardId",
                "isOptional": true
              },
              {
                "name": "DraftRequestParameters",
                "isOptional": true
              },
              {
                "name": "Query",
                "value": "customMetrics | where name == 'MessagesProcessed' | summarize sum(value) by bin(timestamp, 5m)",
                "isOptional": true
              },
              {
                "name": "ControlType",
                "value": "AnalyticsGrid",
                "isOptional": true
              },
              {
                "name": "SpecificChart",
                "value": "Line",
                "isOptional": true
              },
              {
                "name": "PartTitle",
                "value": "Messages Processed (Last Hour)",
                "isOptional": true
              },
              {
                "name": "PartSubTitle",
                "value": "$APP_INSIGHTS_NAME",
                "isOptional": true
              }
            ],
            "type": "Extension/AppInsightsExtension/PartType/AnalyticsPart"
          }
        },
        {
          "position": {
            "x": 6,
            "y": 0,
            "rowSpan": 4,
            "colSpan": 6
          },
          "metadata": {
            "inputs": [
              {
                "name": "Scope",
                "value": {
                  "resourceIds": [
                    "/subscriptions/$SUBSCRIPTION_ID/resourceGroups/$RESOURCE_GROUP/providers/microsoft.insights/components/$APP_INSIGHTS_NAME"
                  ]
                },
                "isOptional": true
              },
              {
                "name": "Query",
                "value": "exceptions | summarize count() by bin(timestamp, 5m)",
                "isOptional": true
              },
              {
                "name": "SpecificChart",
                "value": "Line",
                "isOptional": true
              },
              {
                "name": "PartTitle",
                "value": "Errors & Exceptions",
                "isOptional": true
              }
            ],
            "type": "Extension/AppInsightsExtension/PartType/AnalyticsPart"
          }
        }
      ]
    }
  ],
  "metadata": {
    "model": {
      "timeRange": {
        "value": {
          "relative": {
            "duration": 24,
            "timeUnit": 1
          }
        },
        "type": "MsPortalFx.Composition.Configuration.ValueTypes.TimeRange"
      }
    }
  }
}
EOF

az portal dashboard create \
  --name $DASHBOARD_NAME \
  --resource-group $RESOURCE_GROUP \
  --location "$LOCATION" \
  --input-path $DASHBOARD_JSON_FILE

rm $DASHBOARD_JSON_FILE

echo "✅ Dashboard deployed to Azure Portal!"
