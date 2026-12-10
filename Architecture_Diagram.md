# Event-Driven Notification Agent System

```mermaid
flowchart LR
    Client[Event Producer / Client]

    subgraph Azure[Microsoft Azure]
        SB[Azure Service Bus\nNotification Queue]
        DLQ[Dead-Letter Queue]

        subgraph Runtime[Azure Container Instances]
            Agent[Go Notification Agent\nEvent Consumer + Worker Pool]
            API[gRPC Status API]
        end

        DB[(Azure Database for PostgreSQL\nNotification History)]
        KV[Azure Key Vault\nSecrets and API Tokens]
        ACR[Azure Container Registry\nDocker Images]
        AI[Application Insights +\nLog Analytics]
    end

    SendGrid[SendGrid\nEmail Provider]
    Twilio[Twilio\nSMS Provider]
    User[Notification Recipient]
    Operator[Operations / Admin Client]

    Client -->|Publish notification event| SB
    SB -->|Consume message| Agent
    Agent -->|Persist status and history| DB
    Agent -->|Send email| SendGrid
    Agent -->|Send SMS| Twilio
    SendGrid -->|Email| User
    Twilio -->|SMS| User
    Agent -->|Retry on failure| SB
    SB -->|After max delivery attempts| DLQ

    Operator -->|Authenticated status query| API
    API -->|Read notification status| DB

    KV -.->|Connection strings, API keys, auth token| Agent
    ACR -.->|Pull Docker image| Runtime
    Agent -.->|Logs, metrics, traces| AI
    API -.->|Logs and metrics| AI

    classDef app fill:#dbeafe,stroke:#2563eb,color:#172554
    classDef data fill:#dcfce7,stroke:#16a34a,color:#14532d
    classDef external fill:#ffedd5,stroke:#ea580c,color:#7c2d12
    classDef ops fill:#f3e8ff,stroke:#9333ea,color:#581c87

    class Agent,API app
    class DB,KV,SB,DLQ,ACR data
    class SendGrid,Twilio,User,Client external
    class AI,Operator ops
```

## Flow Summary

1. An event producer publishes a notification request to Azure Service Bus.
2. The Go notification agent consumes the event and processes it using its worker pool.
3. The agent stores the request and delivery status in PostgreSQL.
4. Email requests go to SendGrid; SMS requests go to Twilio.
5. Failed messages are retried and eventually moved to the dead-letter queue.
6. The gRPC API reads PostgreSQL data for authenticated status queries.
7. Key Vault supplies secrets, ACR supplies the Docker image, and Application Insights collects telemetry.


```mermaid
flowchart LR
    EmailService[Email Event Service]
    SMSService[SMS Event Service]
    Queue[Azure Service Bus\nNotification Events]
    Agent[Go Notification Agent]
    Email[SendGrid]
    SMS[Twilio]
    DB[(PostgreSQL)]
    API[gRPC Status API]

    EmailService -->|Email event| Queue
    SMSService -->|SMS event| Queue
    Queue --> Agent

    Agent -->|Send email| Email
    Agent -->|Send SMS| SMS
    Agent -->|Store status| DB
    API -->|Query status| DB
```