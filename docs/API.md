# gRPC API Documentation

The Event-Driven Notification Agent exposes a gRPC API on port `50051` for external systems to query the status of notifications and check system health.

## Service Definition
The gRPC service is defined in `api/proto/notification.proto`.

### `NotificationService`

| Method | Request | Response | Description |
|---|---|---|---|
| `GetStatus` | `GetStatusRequest` | `GetStatusResponse` | Retrieves the current delivery status of a specific notification ID. |

---

## Messages

### `GetStatusRequest`
Used to request the status of a specific notification.

| Field | Type | Description |
|---|---|---|
| `id` | `string` | The UUID of the notification to query. |

**Example (JSON representation):**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000"
}
```

### `GetStatusResponse`
Returns the status, delivery timestamps, and any potential error details.

| Field | Type | Description |
|---|---|---|
| `id` | `string` | The UUID of the notification. |
| `status` | `string` | Current status (e.g., `pending`, `processing`, `delivered`, `failed`). |
| `updated_at` | `string` | ISO-8601 timestamp of the last status change. |
| `error_message` | `string` | Reason for failure (if `status` is `failed`). |

**Example (JSON representation):**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "status": "delivered",
  "updated_at": "2026-09-24T12:00:00Z",
  "error_message": ""
}
```

## Connecting to the API
Since the agent runs in Azure Container Instances (ACI), you can connect to the gRPC server using the container's FQDN and port.

**Example using `grpcurl`**:
```bash
grpcurl -plaintext <your-aci-fqdn>:50051 notification.NotificationService/GetStatus -d '{"id": "your-uuid-here"}'
```
