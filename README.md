# Newcoze Go SDK

Go SDK aligned 1:1 with the Newcoze OpenAPI v1 specification (`docs/openapi.md`).

## Authentication

Only space-bound API Key authentication (`TokenAuth`) is supported:

```go
auth := coze.NewTokenAuth(os.Getenv("NEWCOZE_API_TOKEN"))
client := coze.NewCozeAPI(auth, coze.WithBaseURL("http://localhost:8888"))
```

## Supported Endpoints (11)

| Endpoint | Method |
|---|---|
| `GET /v1/workflows` | `client.Workflows.List` |
| `GET /v1/workflows/:workflow_id` | `client.Workflows.Retrieve` |
| `POST /v1/workflows/run` | `client.Workflows.Runs.Create` |
| `POST /v1/workflows/stream_run` | `client.Workflows.Runs.Stream` |
| `POST /v1/workflows/resume` | `client.Workflows.Runs.Resume` |
| `POST /v1/workflows/stream_resume` | `client.Workflows.Runs.StreamResume` |
| `GET /v1/workflows/:workflow_id/run_histories/:execute_id` | `client.Workflows.Runs.Histories.Retrieve` |
| `POST /v1/workflows/chat` | `client.Workflows.Chat.Stream` |
| `POST /v1/workflows/chat/clear` | `client.Workflows.Chat.Clear` |
| `GET /v1/datasets` | `client.Datasets.List` |
| `POST /v1/datasets/retrieve` | `client.Datasets.Retrieve` |

## Testing

```bash
go test -race ./...
```
