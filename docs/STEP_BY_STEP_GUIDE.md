# Building the Event-Driven Notification Agent from Scratch

This guide is designed for someone who is completely new to this project and wants to build it from the ground up. It explains the "how" and "why" behind the code, the dependencies, and the infrastructure without assuming a specific folder structure.

---

## Step 1: Initializing the Project

First, create a new directory for your project and initialize a Go module. This will keep track of all the dependencies we install.

```bash
mkdir notification-agent && cd notification-agent
go mod init notification-agent
```

Next, install the core dependencies we will need to interact with Azure, databases, and external APIs:

```bash
# Azure SDKs for Service Bus
go get github.com/Azure/azure-sdk-for-go/sdk/messaging/azservicebus

# PostgreSQL Driver
go get github.com/lib/pq

# External APIs
go get github.com/sendgrid/sendgrid-go
go get github.com/twilio/twilio-go

# Environment Variable Loader
go get github.com/joho/godotenv

# Application Insights (Telemetry)
go get github.com/microsoft/ApplicationInsights-Go/appinsights
```

---

## Step 2: Database Schema & Local Environment

We need a PostgreSQL database to store the state of every notification (Pending, Delivered, Failed) and prevent duplicate sends.

Create a SQL script with the following schema:
```sql
CREATE TYPE notification_channel AS ENUM ('email', 'sms', 'in_app');
CREATE TYPE notification_status AS ENUM ('pending', 'processing', 'delivered', 'failed');

CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    recipient VARCHAR(255) NOT NULL,
    channel notification_channel NOT NULL,
    payload JSONB NOT NULL,
    status notification_status NOT NULL DEFAULT 'pending',
    error_reason TEXT,
    created_at TIMESTAMP DEFAULT now()
);
```

To run this locally without cloud costs, you can use a container orchestration tool to spin up a local PostgreSQL container and apply the schema.

---

## Step 3: Core Domain & Architecture

Organize your Go code logically into separate packages to keep the architecture clean.

1. **Domain**: Define the core `Notification` Go struct mapping to the database schema.
2. **Repository**: Write the Go code using `database/sql` to insert and update records in PostgreSQL.
3. **Channels**: Implement a common interface for sending notifications. Write separate handlers that use the Twilio and SendGrid SDKs to actually send messages.
4. **Resilience**: Create a processing engine that wraps the channel sends in retry logic (exponential backoff) and circuit breakers to handle API rate limits gracefully.

---

## Step 4: Connecting to Azure Service Bus

We need to listen for events. Create a messaging component in your code.

Use `azservicebus.NewClientFromConnectionString()` to connect to Azure. The agent will sit in a continuous loop using a `Receiver`, grabbing messages from the queue, unmarshaling the JSON, and passing them to the processing engine we outlined in Step 3.

---

## Step 5: The Agent Entrypoint

Create the main executable file. This file ties everything together:
1. Loads environment variables securely.
2. Connects to PostgreSQL.
3. Initializes the Twilio/SendGrid channels and registers them.
4. Starts the Service Bus consumer in a background Goroutine.
5. Starts a gRPC server on port `50051` so external apps can query the status of notifications.
6. Listens for termination signals (`SIGTERM`) for graceful shutdowns.

---

## Step 6: Infrastructure as Code (Azure CLI)

Instead of clicking through the Azure Portal manually, we automate the cloud creation using the Azure CLI (`az`). You will need to write scripts for:

1. Creating a Resource Group.
2. Provisioning the Azure Service Bus namespace and queue.
3. Spinning up an Azure PostgreSQL Flexible Server.
4. Provisioning an Azure Key Vault (To securely store the SendGrid/Twilio API keys instead of putting them in code).
5. Creating a Log Analytics Workspace and Application Insights instance for telemetry.

---

## Step 7: Dockerizing for the Cloud

We need to run our Go application in Azure Container Instances (ACI). Create a multi-stage Dockerfile:

```dockerfile
# Stage 1: Build the binary
FROM golang:alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o agent-bin ./main_entry_file

# Stage 2: Minimal runtime image
FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/agent-bin .
CMD ["./agent-bin"]
```

Write a deployment script that runs `docker build` and `docker push` to send this image to your Azure Container Registry (ACR).

---

## Step 8: Final Cloud Deployment

Finally, write a script to run `az container create`.
Crucially, this script should use `--secure-environment-variables` to dynamically pull the sensitive API keys out of Azure Key Vault and inject them into the Docker container right as it boots up!

Your Event-Driven Notification Agent is now running in the cloud, listening to Service Bus, and dispatching SMS/Emails!
