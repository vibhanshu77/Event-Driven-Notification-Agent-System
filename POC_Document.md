# Event-Driven Notification Agent System

## Proof of Concept Document

**Document purpose:** Technical POC specification, implementation guide, deployment guide, and evaluation report  
**Technology:** Golang, Azure Service Bus, PostgreSQL, gRPC, SendGrid, Twilio, Docker, Azure Container Instances  
**Document date:** December 10, 2026

---

## 1. Executive Summary

The Event-Driven Notification Agent is a cloud-oriented proof of concept that receives notification events from Azure Service Bus and dispatches them through email, SMS, or in-app channels. The project demonstrates event-driven architecture, resilient background processing, persistent delivery tracking, gRPC status retrieval, containerization, Azure integration, observability, and operational procedures.

The POC separates event producers from notification delivery. Producers create notification requests and publish them to a queue. The Go agent receives those events, validates and persists them, routes each event to the appropriate channel, applies retries and circuit-breaker behavior, and records the final delivery status.

### Primary objectives

1. Decouple notification producers from delivery providers.
2. Process email, SMS, and in-app events asynchronously.
3. Preserve notification state and error details in PostgreSQL.
4. Support reliable retry and dead-letter behavior.
5. Expose notification status through gRPC.
6. Package the application in Docker.
7. Deploy the application to Azure Container Instances.
8. Use Azure Key Vault for sensitive configuration.
9. Monitor the application through Application Insights and logs.
10. Demonstrate multi-channel notification processing through a repeatable POC.

---

## 2. POC Scope

### In scope

- Azure Service Bus message consumption and production.
- Email delivery using SendGrid.
- SMS delivery using Twilio.
- Simulated in-app notification delivery.
- PostgreSQL notification state storage.
- Email, SMS, and in-app event routing.
- Retry and exponential-backoff processing.
- Circuit-breaker protection.
- gRPC status API.
- Structured logging and Application Insights telemetry.
- Docker and Docker Compose support.
- Azure Container Registry and Azure Container Instances deployment scripts.
- Unit, integration, and load-test components.
- Infrastructure setup and operational documentation.

### Out of scope for the POC

- Full mobile push-notification integration.
- Customer-facing notification templates with visual editors.
- Enterprise identity management for every API.
- High availability across regions.
- Kubernetes orchestration.
- Guaranteed exactly-once delivery.
- Advanced queue partitioning or message sharding.
- Production-grade message encryption or custom key management beyond Azure Key Vault.

---

## 3. Business and Technical Problem

Traditional notification code is often embedded in business applications and calls email or SMS providers synchronously. This coupling creates several risks:

- Provider outages delay the original business operation.
- Retrying logic is repeated across services.
- Provider credentials are duplicated across applications.
- Delivery failures are difficult to track consistently.
- Repeated service calls can overload external providers.
- Changes to providers require changes in many applications.

The POC addresses these problems with an asynchronous notification agent. Producers publish a standard notification event once, without knowing whether SendGrid or Twilio is available. The agent owns delivery, persistence, retries, provider routing, and observability.

---

## 4. Solution Overview

```mermaid
flowchart LR
    Producer[Producer Service or CLI]

    subgraph Azure[Microsoft Azure]
        SB[Azure Service Bus\nnotification-events]
        DLQ[Dead-Letter Queue]
        KV[Azure Key Vault]
        ACR[Azure Container Registry]

        subgraph Runtime[Azure Container Instances]
            Agent[Go Notification Agent]
            API[gRPC Server :50051]
        end

        AI[Application Insights]
    end

    PG[(PostgreSQL)]
    SendGrid[SendGrid]
    Twilio[Twilio]
    Client[gRPC Status Client]

    Producer -->|Publish notification event| SB
    SB -->|Receive event| Agent
    Agent -->|Persist and update status| PG
    Agent -->|Email| SendGrid
    Agent -->|SMS| Twilio
    Agent -->|In-app| Inbox[In-app notification state]
    Agent -->|Retry or dead-letter| SB
    SB -->|Max delivery failures| DLQ
    KV -.->|Secrets| Agent
    ACR -.->|Docker image| Runtime
    Agent -.->|Telemetry| AI
    Client -->|GetStatus| API
    API -->|Read status| PG
```

The application uses a queue as an asynchronous boundary. Delivery to external services occurs independently of the producer, allowing the producer to finish quickly and allowing the agent to retry failures centrally.

---

## 5. Architecture Components

### 5.1 Producer

The producer creates notification events and sends them to Azure Service Bus. A Go command-line producer is included in `cmd/producer` for demonstration and testing.

Each event identifies:

- Notification ID.
- Recipient.
- Channel.
- Template ID.
- Provider-independent payload.
- Initial status.

### 5.2 Azure Service Bus

Azure Service Bus provides durable asynchronous message delivery. The POC creates a queue named `notification-events` and applies a maximum delivery count and dead-letter behavior.

Service Bus responsibilities:

- Receive notification events.
- Retry delivery according to queue settings.
- Preserve messages until the agent completes or abandons them.
- Move exhausted messages to a dead-letter queue.

### 5.3 Go Notification Agent

The agent is the central processing component. It:

- Loads environment configuration.
- Creates PostgreSQL and Service Bus clients.
- Registers email, SMS, and in-app channel implementations.
- Receives and unmarshals queued events.
- Saves initial notification records.
- Executes retry and circuit-breaker logic.
- Updates notification status.
- Starts the gRPC server.
- Handles shutdown signals.

### 5.4 Channel Registry

The channel registry resolves a notification channel name to a concrete sender implementation. This prevents provider-specific code from being embedded in the processor.

Supported channel identifiers:

- `email`
- `sms`
- `in_app`

The registry abstraction allows new channels to be added without changing the queue or database model.

### 5.5 Processing Engine

The processing engine is responsible for delivery lifecycle management:

1. Mark the notification as processing.
2. Select a channel sender.
3. Attempt delivery.
4. Retry temporary failures using backoff.
5. Mark the notification as delivered on success.
6. Mark the notification as failed after retry exhaustion.

### 5.6 External Notification Providers

**SendGrid** handles email delivery.

**Twilio** handles SMS delivery.

**In-app** is implemented as a local POC delivery state and is useful for testing without external API charges.

Actual mobile push notification requires Firebase Cloud Messaging, Apple Push Notification service, or another push provider. Email and SMS are not mobile push notifications.

### 5.7 PostgreSQL

PostgreSQL stores notification lifecycle information and supports status queries.

The notifications table records:

- UUID identifier.
- Recipient.
- Channel.
- Template ID.
- JSON payload.
- Status.
- Retry count.
- Error reason.
- Creation time.
- Updated time.

### 5.8 gRPC API

The gRPC server runs on port `50051`. It exposes notification status retrieval so that operational tools and dependent systems do not need direct database access.

### 5.9 Azure Key Vault

Key Vault stores:

- Service Bus connection string.
- PostgreSQL connection string and password.
- SendGrid API key.
- Twilio account SID, authentication token, and source phone number.
- gRPC authentication token.
- Application Insights instrumentation key.

Secret values should not be committed to source control.

### 5.10 Application Insights

The telemetry component records operational events such as processed messages, delivery failures, exceptions, and custom metrics. Structured JSON logs are also emitted to standard output for container log collection.

---

## 6. Notification Event Model

A notification event follows this general structure:

```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "recipient": "user@example.com",
  "channel": "email",
  "template_id": "welcome_email",
  "payload": {
    "first_name": "Vibhanshu"
  },
  "status": "pending"
}
```

For SMS, the recipient is a phone number. For in-app delivery, the recipient can be a user identifier.

### Status lifecycle

- `pending`: The event is waiting for processing.
- `processing`: The agent is attempting delivery.
- `delivered`: The provider accepted or delivered the notification.
- `failed`: Delivery failed after retry or validation rules.

Status terminology should align with provider capabilities. A provider “accepted” response does not always prove end-user receipt.

---

## 7. Database Design

The schema uses PostgreSQL enum types and a UUID primary key.

```sql
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    recipient VARCHAR(255) NOT NULL,
    channel notification_channel NOT NULL,
    template_id VARCHAR(100),
    payload JSONB NOT NULL,
    status notification_status NOT NULL DEFAULT 'pending',
    retry_count INT NOT NULL DEFAULT 0,
    error_reason TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);
```

Indexes support status and recipient queries:

- `idx_notifications_status`
- `idx_notifications_recipient`

The repository exposes save, lookup, and status-update operations.

---

## 8. Processing and Resilience Behavior

### 8.1 Retry policy

A maximum retry count is configured for temporary failures. Delivery attempts should use exponential backoff so the provider is not overwhelmed immediately after an outage.

Recommended sequence:

1. Initial attempt.
2. Backoff delay.
3. Second attempt.
4. Longer backoff delay.
5. Final attempt.
6. Mark failed or route to dead-letter handling.

Provider validation errors and malformed events should not always be retried because retrying cannot correct the underlying payload.

### 8.2 Circuit breaker

The circuit breaker prevents repeated calls to an unavailable provider.

Typical states:

- **Closed:** requests normally reach the provider.
- **Open:** requests fail immediately after the failure threshold is reached.
- **Half-open:** a limited test request determines whether the provider has recovered.

This protects downstream services and reduces repeated network and retry costs.

### 8.3 Dead-letter handling

When a Service Bus message exceeds its configured delivery count, Azure moves it to the dead-letter queue. Operators should inspect the dead-letter reason, correct the provider or payload issue, and replay the event if appropriate.

### 8.4 Idempotency

The POC should use the notification ID as an idempotency or deduplication key before sending. This prevents a retried event from creating duplicate deliveries. Database constraints or provider-level idempotency keys should be used in a production implementation.

---

## 9. gRPC API

### Service

The API service is named `NotificationService` and exposes status retrieval on port `50051`.

### GetStatus

**Request:**

```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000"
}
```

**Response:**

```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "status": "delivered",
  "updated_at": "2026-09-24T12:00:00Z",
  "error_message": ""
}
```

### Example

```bash
grpcurl -plaintext <aci-fqdn>:50051 \
  notification.NotificationService/GetStatus \
  -d '{"id":"123e4567-e89b-12d3-a456-426614174000"}'
```

Production deployments should apply authentication and TLS even though the POC may use a plaintext local connection.

---

## 10. Configuration

Environment variables include:

| Variable | Purpose |
|---|---|
| `SERVICE_BUS_CONNECTION_STRING` | Azure Service Bus connection |
| `SERVICE_BUS_QUEUE_NAME` | Notification queue name |
| `DATABASE_URL` or PostgreSQL variables | PostgreSQL connection |
| `SENDGRID_API_KEY` | SendGrid API key |
| `TWILIO_ACCOUNT_SID` | Twilio account identifier |
| `TWILIO_AUTH_TOKEN` | Twilio authentication token |
| `TWILIO_PHONE_NUMBER` | Twilio source number |
| `GRPC_PORT` | gRPC listening port |
| `APP_INSIGHTS_KEY` | Telemetry instrumentation key |
| `MAX_RETRY_ATTEMPTS` | Maximum retry count |
| `WORKER_POOL_SIZE` | Processing concurrency |
| `LOG_LEVEL` | Logging level |

Configuration variable names should be consistent across `.env.local`, Docker Compose, container deployment, and application code.

---

## 11. Local Development

### 11.1 Prerequisites

- Go toolchain.
- Docker or Docker-compatible runtime.
- PostgreSQL client if testing Azure PostgreSQL directly.
- Azure CLI for cloud scripts.
- Azure Service Bus connection details.
- Optional SendGrid and Twilio credentials.

### 11.2 Start the local environment

```bash
docker compose up --build -d
```

### 11.3 Run the agent

```bash
go run ./cmd/agent
```

### 11.4 Run the producer

```bash
go run ./cmd/producer
```

### 11.5 Run the gRPC client

```bash
go run ./cmd/client
```

### 11.6 Build the agent

```bash
go build -o agent-bin ./cmd/agent
```

---

## 12. Infrastructure Deployment

The Azure automation is organized under `scripts/`.

| Script | Purpose |
|---|---|
| `1 setup-variables.sh` | Defines names and exports shared variables |
| `2 resource-group.sh` | Creates the resource group |
| `3 service-bus.sh` | Creates Service Bus namespace and queue |
| `4 postgresql-database.sh` | Creates PostgreSQL Flexible Server and database |
| `5 container-registry.sh` | Creates Azure Container Registry |
| `6 key-vault.sh` | Creates Key Vault and stores secrets |
| `7 application-insights.sh` | Creates telemetry resources |
| `8 configuration-file.sh` | Creates `.env.local` |
| `9 connection-info.sh` | Produces connection information |
| `10 verification.sh` | Checks existing resources and database connectivity |
| `11 azure-deployment.sh` | Builds and pushes the Docker image |
| `12 container-instance.sh` | Deploys the container instance |
| `13 azure-dashboard.sh` | Creates or updates monitoring dashboard |
| `main.sh` | Runs the infrastructure and deployment sequence |

The scripts should be sourced or run only after Azure authentication and subscription selection are complete.

---

## 13. Azure Resources

The POC provisions or targets the following resource types:

| Resource | Example name |
|---|---|
| Resource group | `rg-notification-agent-poc` |
| Service Bus namespace | `notifyagentsbdev` |
| Service Bus queue | `notification-events` |
| PostgreSQL server | `notifyagentpgserverdev` |
| PostgreSQL database | `notificationdb` |
| Container registry | `notifyagentacrdev` |
| Key Vault | `notifyagentkvdev` |
| Application Insights | `notifyagentaidev` |
| Container instance | `notifyagentacidev` |

Names must be globally unique where Azure requires it, especially for Service Bus namespaces, PostgreSQL servers, registries, and vault names.

---

## 14. Security Considerations

### 14.1 Secrets

Do not store live API keys or database passwords in scripts, `.env.local`, source control, or Docker images. Key Vault is intended to hold production or test secrets.

Scripts with placeholder values should remain placeholders until credentials are supplied through an approved secret-management process.

### 14.2 Azure authentication

Azure CLI authentication should use the intended corporate account and subscription. Behind a corporate proxy or SSL-inspection gateway:

- Add the corporate root certificate to Ubuntu/WSL trust stores.
- Set `REQUESTS_CA_BUNDLE` to the trusted system bundle.
- Set `SSL_CERT_FILE` if necessary.
- Refresh Azure CLI login when a stale session or pending device code occurs.

### 14.3 Database access

Use restricted firewall rules rather than allowing all public IP addresses. Azure database access should be limited to required application and administrator networks.

### 14.4 Container access

Container credentials and environment variables should be protected. ACR admin credentials should be replaced with managed identity or least-privilege access in a production design.

### 14.5 API access

The POC gRPC server should use TLS and authenticated principals before exposing status information outside the POC network.

---

## 15. Testing Strategy

### 15.1 Unit testing

Unit tests verify individual packages and implementations, including:

- Configuration loading.
- Domain models.
- Channel behavior.
- Processing engine behavior.
- Repository behavior.
- Circuit breaker behavior.
- gRPC handlers.

### 15.2 Integration testing

Integration tests validate interactions with PostgreSQL and Service Bus where environment-dependent services are available.

### 15.3 End-to-end testing

The end-to-end flow is:

1. Run the agent.
2. Publish an event through the producer.
3. Consume the event from Service Bus.
4. Route it to the selected channel.
5. Save or update the PostgreSQL record.
6. Query status through gRPC.
7. Verify logs and metrics.

### 15.4 Load testing

The load-test component publishes multiple events to measure queue throughput and processing latency.

The POC target is less than two seconds for normal message processing, subject to provider network latency and test environment capacity.

### 15.5 External provider testing

Live SendGrid and Twilio tests require valid credentials, account credit or balance, sender verification, and recipient verification where required. Tests should be mocked in normal unit-test runs.

---

## 16. Observability

The POC records:

- Messages received.
- Messages processed.
- Processing duration.
- Retry count.
- Delivery failures.
- Provider exceptions.
- Current notification status.
- Service Bus and database dependency failures.

### Operational views

An Azure dashboard can display:

- Request or processing activity.
- Exceptions and failures.
- Dead-letter queue depth.
- Processing latency.
- Container health.

Application Insights is not a replacement for queue or database monitoring. Production operation should include separate alerts for queue depth, DLQ growth, database availability, container health, and provider failures.

---

## 17. Deployment Procedure

### 17.1 Authenticate Azure

```bash
az login
az account set --subscription "<subscription-id>"
az account show
```

For corporate proxy environments, set the trusted CA bundle before login.

### 17.2 Provision infrastructure

Run the infrastructure scripts in sequence:

```bash
bash 'scripts/1 setup-variables.sh'
bash 'scripts/2 resource-group.sh'
bash 'scripts/3 service-bus.sh'
bash 'scripts/4 postgresql-database.sh'
bash 'scripts/5 container-registry.sh'
bash 'scripts/6 key-vault.sh'
bash 'scripts/7 application-insights.sh'
bash 'scripts/8 configuration-file.sh'
bash 'scripts/9 connection-info.sh'
bash 'scripts/10 verification.sh'
```

For an end-to-end deployment, scripts 11 through 13 build and deploy the container and dashboard.

### 17.3 Build and push

```bash
az acr login --name <registry-name>
docker build -t <registry>.azurecr.io/notification-agent:latest .
docker push <registry>.azurecr.io/notification-agent:latest
```

### 17.4 Deploy

```bash
az container create \
  --resource-group rg-notification-agent-poc \
  --name notifyagentacidev \
  --image <registry>.azurecr.io/notification-agent:latest
```

The complete project deployment script should be reviewed before execution because it creates billable Azure resources.

---

## 18. Operational Runbook

### Container is not starting

1. Check container logs.
2. Verify environment variables.
3. Verify database and Service Bus connection strings.
4. Verify PostgreSQL firewall access.
5. Verify ACR credentials.
6. Restart the container after configuration changes.

### Queue is not processing

1. Confirm queue messages exist.
2. Verify agent container status.
3. Check Service Bus connection permissions.
4. Check structured logs for receive or parsing errors.
5. Confirm the agent has access to PostgreSQL.

### Notification remains pending

1. Confirm the channel is valid.
2. Check recipient format.
3. Verify provider credentials.
4. Inspect circuit-breaker state.
5. Inspect database error reason.

### Provider failures increase

1. Check SendGrid or Twilio service status.
2. Verify account balance or credits.
3. Verify sender or recipient authorization.
4. Check API credentials and expiration.
5. Inspect Application Insights exceptions.

### Dead-letter queue grows

1. Inspect message body and dead-letter reason.
2. Fix malformed event or provider configuration.
3. Replay only after the root issue is resolved.
4. Consider increasing the maximum delivery count if the failure is temporary and retry-safe.

---

## 19. Success Criteria

| Criterion | Target |
|---|---|
| Go packages compile | Pass |
| Unit tests | Core unit suites pass |
| Code coverage | At least 70% target |
| gRPC status endpoint | Functional |
| Message processing latency | Less than 2 seconds for normal POC events |
| Zero data loss | Persistence and queue completion behavior must be verified |
| Email and SMS routing | Functional with valid provider credentials |
| Container deployment | Docker image runs on ACI |
| Monitoring | Logs and telemetry available |
| Documentation | README, API, architecture, and runbook complete |

The POC evidence should include test output, screenshots, logs, database records, queue metrics, and gRPC responses.

---

## 20. Current POC Status and Known Risks

### Implemented areas

- Go module and package structure.
- Azure Service Bus producer and receiver clients.
- PostgreSQL repository and migrations.
- Notification domain model.
- Channel registry for email, SMS, and in-app delivery.
- Processing engine with resilience components.
- gRPC server and client components.
- SendGrid and Twilio SDK integrations.
- Application Insights telemetry.
- Docker and Docker Compose support.
- Azure infrastructure scripts.
- Unit and load-test components.
- README and operational documentation.

### Environment-dependent validation

- Live SendGrid testing requires valid credits and sender configuration.
- Live Twilio testing requires account authorization and recipient verification.
- Azure deployment requires successful login and subscription access.
- Corporate SSL proxy configuration may require a trusted root certificate.
- PostgreSQL migration and Azure database connectivity require provisioned infrastructure.

### Hardening items

- Keep live credentials out of scripts and source control.
- Replace broad PostgreSQL firewall access with restricted rules.
- Standardize environment variable names across code and deployment scripts.
- Add duplicate-event protection and provider idempotency keys.
- Add TLS and authentication to gRPC.
- Replace ACR admin credentials with managed identity where possible.
- Mock external providers in unit tests.
- Remove live-provider calls from tests that should be deterministic.
- Add health checks and container startup dependency handling.

---

## 21. Recommended Demo Flow

1. Start or open the deployed agent container.
2. Publish a pending email event with the producer.
3. Show the message entering Azure Service Bus.
4. Show the agent processing the event.
5. Query notification status through gRPC.
6. Show the PostgreSQL record.
7. Publish an SMS event.
7. Show routing to Twilio or explain the live-provider dependency.
8. Show an in-app event using the no-cost test channel.
9. Show Application Insights or container logs.
10. Demonstrate the dead-letter or retry path using a controlled failure.

A 5-7 minute demo should focus on event flow, persistence, routing, resilience, and observability rather than provider setup details.

---

## 22. Challenges and Solutions

| Challenge | Solution |
|---|---|
| External provider outages | Retry and circuit-breaker patterns |
| Expensive or unreliable live tests | Mock provider calls and provide an in-app test channel |
| Distributed status tracking | PostgreSQL notification history |
| Secret management | Azure Key Vault |
| Queue failures | Dead-letter queue and replay procedures |
| Repeated provider logic | Channel registry and sender abstraction |
| Cloud-only environment setup | Bash/Azure CLI automation |
| Containerization dependencies | Multi-stage Docker build |
| SSL interception behind corporate proxy | Import corporate/root certificates and configure CA bundles |
| Azure authentication mismatch | Refresh login context and set the active subscription |

---

## 23. Deliverables

- Source code repository.
- Architecture diagram.
- Technology stack description.
- Go implementation.
- PostgreSQL migrations.
- Azure setup and deployment scripts.
- Dockerfile and Docker Compose configuration.
- gRPC proto, server, and client documentation.
- Unit and load tests.
- README.
- API documentation.
- Operations runbook.
- POC document.
- Demo script and presentation material.

---

## 24. Conclusion

The Event-Driven Notification Agent POC demonstrates how Go and Azure services can form a scalable notification processing boundary. The architecture improves separation of concerns by moving queue consumption, provider routing, retry handling, persistence, and status retrieval into a dedicated agent.

The POC is suitable as a foundation for an enterprise notification platform, with further work required for managed identity, TLS, exactly-once or duplicate protection, stronger authorization, multi-region resilience, and production monitoring.
