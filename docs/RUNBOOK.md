# Runbook: Operations & Troubleshooting

This runbook provides operational guidelines for maintaining and troubleshooting the Event-Driven Notification Agent running in Azure.

## 1. Checking Agent Health
If notifications are not being processed, verify the agent's health:

**Check Container Logs**
1. Open the Azure Portal.
2. Navigate to your Azure Container Instance (`notifyagentacidev`).
3. Click on **Containers** -> **Logs**.
4. You should see logs like:
   `Starting gRPC server`
   `Agent initialized. Listening for messages...`

If the container is in a `CrashLoopBackOff` state, it usually indicates missing environment variables or invalid connection strings.

## 2. Handling Dead-Lettered Messages
The agent is configured to retry sending a notification up to 3 times using an exponential backoff strategy. If all attempts fail, the agent will throw an error and Service Bus will automatically move the message to the **Dead-Letter Queue (DLQ)**.

**How to inspect the DLQ:**
1. Navigate to the Azure Service Bus namespace in the Azure Portal.
2. Select the `notification-events` queue.
3. Open the **Service Bus Explorer (preview)**.
4. Click on **Peek -> Dead-letter**.
5. You can inspect the message payload and the reason for failure (e.g., "MaxDeliveryCountExceeded").

**How to replay DLQ messages:**
You can use the Service Bus Explorer to manually receive messages from the dead-letter queue and send them back to the main queue once the underlying issue (e.g., expired API key) is resolved.

## 3. Resolving Circuit Breaker Trips
The agent uses a circuit breaker pattern (via `sonyflake` or `gobreaker`) to prevent overwhelming external APIs (SendGrid/Twilio) during outages.

**Symptoms:**
- Logs display `circuit breaker is open`
- Notifications fail instantly without waiting for a timeout.

**Resolution:**
The circuit breaker is self-healing. It will transition to a `half-open` state after a predefined timeout (default: 60 seconds) and allow a test request through. If the API is back online, it will close and resume normal operations. No manual intervention is required.

## 4. Updating API Keys
If the SendGrid or Twilio API keys are compromised or expired:

1. Navigate to your Azure Key Vault (`notifyagentkvdev`).
2. Go to **Secrets** and create a new version of the compromised secret (e.g., `SENDGRID-API-KEY`).
3. The ACI container will *not* automatically pull the new secret. You must restart the container.
4. Run:
   ```bash
   az container restart --name notifyagentacidev --resource-group rg-notification-agent-poc
   ```

## 5. Monitoring Telemetry
The agent is instrumented with Application Insights.

1. Navigate to your Azure Application Insights instance.
2. Open the **NotificationAgentDashboard**.
3. Watch for spikes in `ProcessingFailures`.
4. If failures spike, go to the **Failures** tab in App Insights to see the stack traces and `TrackException` events to identify the root cause (e.g., "Twilio balance exhausted").
