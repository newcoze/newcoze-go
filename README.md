# Newcoze Go SDK

Go SDK aligned 1:1 with the Newcoze OpenAPI v1 specification (`newcoze/docs/openapi.md`).

## Install

```bash
go get github.com/newcoze/newcoze-go
```

## Authentication

Only space-bound API Key authentication (`TokenAuth`) is supported.
The SDK does not embed any endpoint: `baseURL` is required and has to point at your own
Newcoze deployment.

```go
import (
    "os"

    "github.com/newcoze/newcoze-go"
)

auth := newcoze.NewTokenAuth(os.Getenv("NEWCOZE_API_TOKEN"))
client := newcoze.NewAPI(auth, os.Getenv("NEWCOZE_API_BASE"))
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
| `POST /v1/datasets/retrieval` | `client.Datasets.Retrieve` |

## Client Options

| Option | Description |
|---|---|
| `newcoze.WithHttpClient(client)` | Use a custom `http.Client` (timeouts, proxies, TLS). |
| `newcoze.WithLogLevel(level)` | Set the log level (`LogLevelTrace` … `LogLevelError`). |
| `newcoze.WithLogger(logger)` | Plug in a custom `Logger` implementation. |
| `newcoze.WithEnableLogID(true)` | Forward the `K_LOGID` context value as the `X-Tt-Logid` header. |
| `newcoze.WithHeaders(headers)` | Add default headers to every request. |

## Error Handling

Business failures are returned as `*newcoze.Error` (carrying `Code`, `Message` and `LogID`):

```go
if _, err := client.Workflows.Retrieve(ctx, req); err != nil {
    if apiErr, ok := newcoze.AsError(err); ok {
        fmt.Println(apiErr.Code, apiErr.Message, apiErr.LogID)
    }
}
```

## Examples

Runnable examples live under [`examples/`](./examples):

| Example | Endpoint |
|---|---|
| `examples/workflows/list` | `GET /v1/workflows` |
| `examples/workflows/runs/create` | `POST /v1/workflows/run` |
| `examples/workflows/runs/async_run` | `POST /v1/workflows/run` + run history |
| `examples/workflows/runs/stream` | `POST /v1/workflows/stream_run` |
| `examples/workflows/chat/stream` | `POST /v1/workflows/chat` |
| `examples/datasets/list` | `GET /v1/datasets` + `POST /v1/datasets/retrieval` |
| `examples/client/init` | client construction options |
| `examples/client/log` | logging setup |
| `examples/client/error` | error handling |

Every example reads `NEWCOZE_API_BASE` and `NEWCOZE_API_TOKEN` from the environment.

## Testing

```bash
go test -race ./...
```
