# Event-Driven Notification Agent System

A resilient, scalable event-driven notification agent written in Go. This system acts as a reliable consumer for Azure Service Bus, processing incoming notification events and dispatching them via multiple channels (Email, SMS, In-App).

## Architecture Overview

```mermaid
graph TD
    subgraph Client Applications
        P[Producer/Clients]
    end

    subgraph Azure Cloud
        SB[Azure Service Bus Queue]
        KV[Azure Key Vault]
        ACR[Azure Container Registry]
        ACI[Azure Container Instances]
        AI[Application Insights]
    end

    subgraph External Services
        PG[(PostgreSQL Database)]
        SG[SendGrid API]
        TW[Twilio API]
    end

    P -- Push Events --> SB
    SB -- Consume Events --> ACI
    ACI -- Read Secrets --> KV
    ACR -- Pull Image --> ACI
    ACI -- Telemetry/Metrics --> AI
    
    ACI -- Store State --> PG
    ACI -- Send Email --> SG
    ACI -- Send SMS --> TW
```

## Core Features
- **Event-Driven**: Asynchronously consumes events from Azure Service Bus.
- **Multi-Channel**: Supports dynamic routing to Email (SendGrid), SMS (Twilio), and In-App channels.
- **Resilience**: Implements circuit breakers (using `sonyflake`/`gobreaker`) and exponential backoff retries.
- **Observability**: Fully instrumented with Azure Application Insights (Custom Metrics, Dependencies, and Exceptions).
- **gRPC API**: Exposes a gRPC server for querying notification statuses and health checks.
- **Secure**: Integrates with Azure Key Vault to dynamically inject secrets securely at runtime without hardcoding them in images.

## Project Structure
```text
├── cmd/
│   └── agent/           # Main application entrypoint
├── internal/
│   ├── channel/         # Channel implementations (Email, SMS, In-App)
│   ├── config/          # Environment configuration loading
│   ├── domain/          # Domain models (Notification, Status)
│   ├── engine/          # Core processing engine with retries & circuit breakers
│   ├── grpc/            # gRPC server and handlers
│   ├── logger/          # Structured logging setup
│   ├── messaging/       # Azure Service Bus consumer client
│   ├── repository/      # PostgreSQL repository implementation
│   └── telemetry/       # Azure Application Insights integration
├── scripts/             # Infrastructure setup scripts (Azure CLI)
├── test/                # Unit and Integration tests
├── docs/                # Project Documentation (Runbook, API)
├── Dockerfile           # Multi-stage Docker build
└── docker-compose.yml   # Local development environment
```

## Configuration and Local Development

1. Copy `.env.example` to `.env` and set a strong `POSTGRES_PASSWORD` plus your SendGrid and Twilio credentials. Never commit either file.
2. Ensure Docker is installed and running.
3. Provision Azure resources with the Azure CLI logged into the intended subscription:
```bash
bash scripts/main.sh
```
   The provisioning flow creates `.env.local` with runtime connection values. This file is also secret and is ignored by Git.
4. Start the application:
```bash
docker compose up --build -d
```

For an existing environment, supply the runtime variables in `.env.local` and run `docker compose up --build`; do not commit runtime credentials.

## Deployment to Azure

The `scripts/` directory contains Bash scripts for provisioning Azure resources and deploying the container. Configure `.env` first, then run `bash scripts/main.sh` from the project root. The scripts require Azure CLI, Docker, `psql`, and OpenSSL; provisioning and deployment incur Azure charges.

If any credentials previously present in scripts are real or have been shared/pushed, revoke and rotate them with their providers before use.

## Documentation

For more detailed information on operating and interacting with the system, see the following documentation:
- [Runbook & Operations Guide](docs/RUNBOOK.md)
- [gRPC API Documentation](docs/API.md)
