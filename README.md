# Event-Driven Notification Agent System

A resilient, scalable event-driven notification agent written in Go. It consumes events from Azure Service Bus, sends email and SMS notifications, logs In-App notifications, stores notification status in PostgreSQL, and exposes a gRPC status API.

## Architecture Overview

```mermaid
flowchart LR
    Client[Event Producer / Client]

    subgraph Azure[Microsoft Azure]
        SB[Azure Service Bus\nNotification Queue]
        subgraph Runtime[Azure Container Instances]
            Agent[Go Notification Agent\nEvent Consumer + Processor]
            API[gRPC Status API]
        end

        DB[(Azure Database for PostgreSQL\nNotification History)]
        KV[Azure Key Vault\nProvisioned Secrets]
        ACR[Azure Container Registry\nDocker Images]
        AI[Application Insights +\nLog Analytics]
    end

    Provisioner[Azure CLI / Bash Provisioning]
    SendGrid[SendGrid\nEmail Provider]
    Twilio[Twilio\nSMS Provider]
    InApp[In-App Handler\nLog only; no inbox storage]
    User[Notification Recipient]
    Operator[Operations / Admin Client]

    Client -->|Publish notification event| SB
    SB -->|Consume message| Agent
    Agent -->|Persist status and history| DB
    Agent -->|Send email| SendGrid
    Agent -->|Send SMS| Twilio
    Agent -->|In-App notification| InApp
    SendGrid -->|Email| User
    Twilio -->|SMS| User

    Operator -->|Status query| API
    API -->|Read notification status| DB

    Provisioner -->|Store credentials| KV
    Provisioner -->|Deploy with secure environment variables| Runtime
    ACR -.->|Pull Docker image| Runtime
    Agent -.->|Logs, metrics, traces| AI
    API -.->|Logs and metrics| AI

    classDef app fill:#dbeafe,stroke:#2563eb,color:#172554
    classDef data fill:#dcfce7,stroke:#16a34a,color:#14532d
    classDef external fill:#ffedd5,stroke:#ea580c,color:#7c2d12
    classDef ops fill:#f3e8ff,stroke:#9333ea,color:#581c87

    class Agent,API app
    class DB,KV,SB,ACR data
    class SendGrid,Twilio,InApp,User,Client external
    class AI,Operator ops
```

## Core Features
- **Event-Driven**: Asynchronously consumes events from Azure Service Bus.
- **Multi-Channel**: Routes notifications to Email (SendGrid), SMS (Twilio), and In-App handling. The current In-App implementation logs the notification; it does not persist an inbox.
- **Resilience**: Implements per-channel circuit breakers with `gobreaker` and exponential backoff retries.
- **Observability**: Fully instrumented with Azure Application Insights (Custom Metrics, Dependencies, and Exceptions).
- **gRPC API**: Exposes a gRPC endpoint for querying notification status. The current server does not implement authentication.
- **Secrets**: Provisioning scripts store credentials in Azure Key Vault and pass runtime secrets to Azure Container Instances as secure environment variables. The application does not currently fetch secrets from Key Vault at runtime.

## Project Structure
```text
├── cmd/
│   ├── agent/           # Notification worker and gRPC server
│   ├── producer/        # Service Bus event producer
│   └── client/          # gRPC status-query client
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
├── test/                # Unit tests and load-test program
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
