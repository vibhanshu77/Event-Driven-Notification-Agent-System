# Codebase Architecture & File Explanations

This document provides a comprehensive breakdown of every file in the Event-Driven Notification Agent System and explains its specific role and use case.

---

## 1. Entrypoints (`cmd/`)
The `cmd/` directory contains the actual executables (the "main" functions) that start the applications.

* **`cmd/agent/main.go`**
  * **Use Case**: This is the heart of the project. It starts the Notification Agent. It loads configurations, connects to the database, registers the notification channels (Email, SMS), spins up the Service Bus consumer in the background, and starts the gRPC server.

* **`cmd/producer/main.go`**
  * **Use Case**: A helper script that simulates an external system (like a user signup service). When run, it generates a dummy notification payload and pushes it into the Azure Service Bus queue for the agent to process.

* **`cmd/client/main.go`**
  * **Use Case**: A command-line gRPC client. It is used to ping the Agent's gRPC server to query the status of a specific notification ID (e.g., checking if it was "delivered" or "failed").

---

## 2. Core Business Logic (`internal/`)
The `internal/` directory contains all the private application code, organized by domain.

### Domain Models
* **`internal/domain/notification.go`**
  * **Use Case**: Defines the core `Notification` Go struct. This dictates the exact shape of the JSON messages we expect from Service Bus (ID, Recipient, Message, Channel, Status).

### Notification Channels
* **`internal/channel/channel.go`**
  * **Use Case**: Defines the `NotificationSender` interface and a `Registry`. It allows the agent to dynamically route messages to the correct channel without hardcoding `if/else` logic everywhere.
* **`internal/channel/email.go`**
  * **Use Case**: Implements the `NotificationSender` interface. Uses the SendGrid SDK to dispatch emails.
* **`internal/channel/sms.go`**
  * **Use Case**: Implements the `NotificationSender` interface. Uses the Twilio SDK to dispatch SMS text messages.
* **`internal/channel/inapp.go`**
  * **Use Case**: A dummy channel used primarily for load testing. It simulates a successful send without making network calls that cost money.

### Processing Engine
* **`internal/engine/processor.go`**
  * **Use Case**: The brains of the operation. It receives a notification, looks up the correct channel from the registry, and attempts to send it. It wraps the send attempt in retry logic (exponential backoff) and updates the database with "processing", "delivered", or "failed".

### Resilience
* **`internal/resilience/breaker.go`**
  * **Use Case**: Implements a Circuit Breaker pattern using `sonyflake` or `gobreaker`. If SendGrid or Twilio goes down, this circuit trips and immediately fails subsequent requests to prevent overwhelming the APIs, until they recover.

### Database Repository
* **`internal/repository/postgres.go`**
  * **Use Case**: The data access layer. Contains all the SQL queries to `INSERT` and `UPDATE` notification records in the PostgreSQL database.

### Messaging (Queue)
* **`internal/messaging/consumer.go`**
  * **Use Case**: Uses the Azure SDK to connect to Service Bus. It sits in a continuous loop, receiving messages from the queue, parsing the JSON, and handing them over to the `processor.go`.

### gRPC API
* **`internal/grpc/server.go`**
  * **Use Case**: Implements the gRPC server that listens on port `50051`. It exposes the `GetStatus` endpoint to allow external services to query the database.
* **`api/proto/notification.proto`**
  * **Use Case**: The Protocol Buffers file that defines the gRPC contract (the request and response payloads).

### Observability & Config
* **`internal/config/config.go`**
  * **Use Case**: Parses environment variables (like API keys and connection strings) into a strongly-typed Go struct so the app can use them safely.
* **`internal/logger/logger.go`**
  * **Use Case**: Configures structured JSON logging (`slog`) so logs are easily readable by machines and cloud monitors.
* **`internal/telemetry/appinsights.go`**
  * **Use Case**: Integrates with Azure Application Insights to track custom metrics (Messages Processed) and error stack traces.

---

## 3. Infrastructure & Deployment (`scripts/` & Root)

* **`Dockerfile`**
  * **Use Case**: Packages the Go application into a lightweight Alpine Linux container so it can run identically on any machine or cloud provider.
* **`docker-compose.yml`**
  * **Use Case**: Spins up a local PostgreSQL database container for testing without needing to pay for Azure resources.
* **`migrations/001_init_schema.sql`**
  * **Use Case**: The SQL script that creates the `notifications` table and enum types in PostgreSQL.
* **`scripts/1 setup-variables.sh` to `10 verification.sh`**
  * **Use Case**: Bash scripts that use the Azure CLI to provision Resource Groups, Service Bus, PostgreSQL, Key Vault, and Application Insights from scratch.
* **`scripts/11 azure-deployment.sh`**
  * **Use Case**: Compiles the Dockerfile and pushes the image to Azure Container Registry (ACR).
* **`scripts/12 container-instance.sh`**
  * **Use Case**: Provisions the Azure Container Instance (ACI) in the cloud to run the agent, injecting secrets dynamically from Key Vault.
* **`scripts/13 azure-dashboard.sh`**
  * **Use Case**: Automates the creation of an Azure Portal Dashboard to visualize telemetry metrics.
* **`scripts/main.sh`**
  * **Use Case**: A master script that executes scripts 1 through 13 in sequential order for a one-click deployment.

---

## 4. Testing (`test/`)
* **`test/unit_test/`**
  * **Use Case**: Contains Go unit tests to verify that individual functions (like the circuit breaker or database queries) work in isolation.
* **`test/load_test/main.go`**
  * **Use Case**: A benchmarking script. It rapidly generates 50 messages and pushes them into Service Bus to test how fast the agent can process them under load.
