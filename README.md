# Newcoze Go SDK

Official Go SDK for the **Newcoze OpenAPI v1** (`/v1/*`): workflows, chatflows, and knowledge datasets.

Module path: **`github.com/newcoze/newcoze-go`**. Uses generics for pagination (`NumberPaged[T]`) and SSE streams (`Stream[T]`). At runtime it depends **only on the Go standard library**. License: **MIT**.

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

- Repository: <https://github.com/newcoze/newcoze-go> (default branch `main`, **no Git tags yet**)
- Official documentation (planned domain `docs.newcoze.com`, hosted on Cloudflare Pages once deployed — not live yet):
  - Quickstart: [中文](https://docs.newcoze.com/sdk/go/quickstart) | [English](https://docs.newcoze.com/en/sdk/go/quickstart)
  - SDK overview: [中文](https://docs.newcoze.com/sdk/go/) | [English](https://docs.newcoze.com/en/sdk/go/)
  - Topics: [Workflows](https://docs.newcoze.com/en/sdk/go/workflows) · [Chatflows](https://docs.newcoze.com/en/sdk/go/chatflows) · [Datasets](https://docs.newcoze.com/en/sdk/go/datasets) · [Errors](https://docs.newcoze.com/en/sdk/go/errors) (replace `/en/` with nothing for Chinese, e.g. `https://docs.newcoze.com/sdk/go/workflows`)
  - Newcoze server deployment: [Installation (English)](https://docs.newcoze.com/en/guide/installation) | [安装部署 (中文)](https://docs.newcoze.com/guide/installation)

## Scope and Boundaries

- Covers **all 12 `/v1/*` OpenAPI endpoints**, authenticated with a workspace API key (`sk-...`) via `Authorization: Bearer <token>`.
- **Does not** wrap Studio's internal `/api/*` endpoints (browser session cookies) for workspace management, publishing flows, uploading documents, MCP, Skills, or key administration. Use the console for those.
- Only calls **published** workflows/chatflows and **enabled, published** built-in datasets (external datasets use version `external`). Unpublished drafts return `Code = 400`.
- **Chat is streaming-only**: `POST /v1/workflows/chat` always returns SSE, so Go exposes **only `client.Workflows.Chat.Stream`** — there is no non-stream chat method.
- The SDK embeds **no default base URL** — `baseURL` is required when calling `NewAPI`.

## Installation

Requires **Go >= 1.18** (declared as `go 1.18` in this SDK's `go.mod`; the Newcoze server backend itself requires Go 1.27.3, which is separate). Check with `go version`.

Because the repository currently has **no Git tags**, install by branch name or commit SHA — Go resolves these to pseudo-versions:

```bash
# Option 1: follow main branch (resolves to a pseudo-version such as v0.0.0-2026...-...)
go get github.com/newcoze/newcoze-go@main

# Option 2: pin an exact commit SHA (recommended for production reproducibility)
go get github.com/newcoze/newcoze-go@<commit-sha>
```

Initialize your project if starting from scratch:

```bash
mkdir my-newcoze-app && cd my-newcoze-app
go mod init example.com/mynewcozeapp
go get github.com/newcoze/newcoze-go@main
```

Local development with a `replace` directive:

```bash
git clone https://github.com/newcoze/newcoze-go.git
go mod edit -replace=github.com/newcoze/newcoze-go=/abs/path/to/newcoze-go
go mod tidy
```

If `proxy.golang.org` is unreachable on your network, set a mirror first: `go env -w GOPROXY=https://goproxy.cn,direct`.

## Client Structure and API Key Scopes

`newcoze.NewAPI(auth, baseURL, opts...)` returns a **`newcoze.API` struct value** (not a pointer), and `newcoze.NewTokenAuth(token)` returns an `Auth`:

```text
client (newcoze.API)
├── Workflows (*workflows)
│   ├── List / Retrieve
│   ├── Runs (*workflowRuns)
│   │   ├── Create / Stream / Resume / StreamResume
│   │   └── Histories (*workflowRunsHistories)
│   │       └── Retrieve
│   └── Chat (*workflowsChat)
│       └── Stream / Clear
└── Datasets (*datasets)
    └── List / Retrieve / ListVersions
```

- `baseURL` is required and trailing `/` characters are stripped automatically. Empty `baseURL` fails with a `*newcoze.Error` (`Code = 400`, `"base url is required..."`).
- Pass resource IDs as **strings** (`WorkflowID`, `ExecuteID`, `DatasetID`, `KnowledgeID`, etc.).

| Scope | SDK methods covered |
| --- | --- |
| `workflows:read` | `Workflows.List`, `Workflows.Retrieve`, `Workflows.Runs.Histories.Retrieve` |
| `workflows:run` | `Workflows.Runs.Create`, `Workflows.Runs.Stream`, `Workflows.Runs.Resume`, `Workflows.Runs.StreamResume`, `Workflows.Chat.Stream`, `Workflows.Chat.Clear` |
| `datasets:read` | `Datasets.List`, `Datasets.ListVersions` (**does NOT include retrieval**) |
| `datasets:retrieve` | `Datasets.Retrieve` (**separate scope** — a key with only `datasets:read` gets HTTP 403) |
| `"*"` | Wildcard for all of the above |

> Note: The current Admin Console create-key dialog does not expose a scope selector, so keys created there default to `["*"]`. For restricted least-privilege keys, create them through the admin API with explicit `scopes`.

## Environment Variables

```bash
export NEWCOZE_API_TOKEN="sk-your-api-key"
export NEWCOZE_API_BASE="http://localhost:8888"   # Root URL — do NOT append /v1
```

## Quickstart

Create `main.go` in a module with `github.com/newcoze/newcoze-go` installed:

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	newcoze "github.com/newcoze/newcoze-go"
)

func main() {
	token := os.Getenv("NEWCOZE_API_TOKEN")
	baseURL := os.Getenv("NEWCOZE_API_BASE")
	if baseURL == "" {
		baseURL = "http://localhost:8888"
	}
	if token == "" {
		log.Fatal("please set NEWCOZE_API_TOKEN")
	}

	// NewTokenAuth returns newcoze.Auth; NewAPI returns a value of type newcoze.API (not a pointer).
	auth := newcoze.NewTokenAuth(token)
	client := newcoze.NewAPI(auth, baseURL)

	// Note: the default http.Client has Timeout: 60s, which limits the ENTIRE response-body read.
	// For long streams, pass WithHttpClient(&http.Client{Timeout: 0}) and control deadlines via ctx.

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// 1. List published workflows (WorkflowMode is *WorkflowMode)
	mode := newcoze.WorkflowModeWorkflow
	pager, err := client.Workflows.List(ctx, &newcoze.ListWorkflowReq{
		WorkflowMode: &mode,
		PageNum:      1,
		PageSize:     20,
	})
	if err != nil {
		log.Fatalf("list workflows failed: %v", err)
	}

	var workflowID string
	for pager.Next() {
		info := pager.Current()
		fmt.Printf("workflow: id=%s name=%s latest_version=%s mode=%s\n",
			info.WorkflowID, info.WorkflowName, info.LatestVersion, info.WorkflowMode)
		if workflowID == "" {
			workflowID = info.WorkflowID
		}
	}
	if err := pager.Err(); err != nil {
		log.Fatalf("pager error: %v", err)
	}
	fmt.Printf("total=%d logid=%s\n", pager.Total(), pager.Response().LogID())

	if workflowID == "" {
		workflowID = os.Getenv("NEWCOZE_WORKFLOW_ID") // or hardcode a known published workflow ID
	}

	// 2. Run a workflow synchronously (request struct is RunWorkflowsReq — plural "Workflows")
	runResp, err := client.Workflows.Runs.Create(ctx, &newcoze.RunWorkflowsReq{
		WorkflowID: workflowID,
		Parameters: map[string]any{
			"query": "What is the headphone warranty policy?",
		},
		// IsAsync: true submits in the background and returns immediately with ExecuteID set.
	})
	if err != nil {
		log.Fatalf("run workflow failed: %v", err)
	}

	// runResp.Data is a JSON *string* — unmarshal it again to get the End node outputs map.
	var outputs map[string]any
	if err := json.Unmarshal([]byte(runResp.Data), &outputs); err != nil {
		log.Fatalf("unmarshal data failed (raw Data=%s): %v", runResp.Data, err)
	}

	fmt.Printf("executeID=%s debugURL=%s logid=%s outputs=%+v\n",
		runResp.ExecuteID, runResp.DebugURL, runResp.LogID(), outputs)
}
```

Run with:

```bash
go run .
```

Key conventions:
- Outside of dataset retrieval, responses are unwrapped from the HTTP `data` envelope and checked against business `code`: **if `err == nil`, the call succeeded** (there is no `Code` field on `RunWorkflowsResp` — check `err`). Access request trace IDs via `resp.LogID()` or `pager.Response().LogID()`.
- `RunWorkflowsReq` fields: `WorkflowID` (`string`), `Parameters` (`map[string]any`, keys match Start node variable names), `IsAsync` (`bool`, `true` for background async), `WorkflowVersion` (`string`, optional). `Create` is used for both sync and async run.
- `RunWorkflowsResp` fields: `Data` (`string`, JSON string of End outputs — may be empty when `IsAsync` or interrupted), `ExecuteID`, `DebugURL`, `Usage` (`*Usage` with `InputCount`/`OutputCount`/`TokenCount`), `InterruptData`.

## All 12 Endpoints

| HTTP endpoint | Go method | Scope |
| --- | --- | --- |
| `GET /v1/workflows` | `client.Workflows.List(ctx, *ListWorkflowReq) (NumberPaged[WorkflowInfo], error)` | `workflows:read` |
| `GET /v1/workflows/{workflow_id}` | `client.Workflows.Retrieve(ctx, *RetrieveWorkflowReq) (*RetrieveWorkflowResp, error)` | `workflows:read` |
| `POST /v1/workflows/run` | `client.Workflows.Runs.Create(ctx, *RunWorkflowsReq) (*RunWorkflowsResp, error)` | `workflows:run` |
| `POST /v1/workflows/stream_run` | `client.Workflows.Runs.Stream(ctx, *RunWorkflowsReq, ...Option) (Stream[WorkflowEvent], error)` | `workflows:run` |
| `GET /v1/workflows/{workflow_id}/run_histories/{execute_id}` | `client.Workflows.Runs.Histories.Retrieve(ctx, *RetrieveWorkflowsRunsHistoriesReq) (*RetrieveWorkflowRunsHistoriesResp, error)` | `workflows:read` |
| `POST /v1/workflows/resume` | `client.Workflows.Runs.Resume(ctx, *ResumeRunWorkflowsReq) (*RunWorkflowsResp, error)` | `workflows:run` |
| `POST /v1/workflows/stream_resume` | `client.Workflows.Runs.StreamResume(ctx, *ResumeRunWorkflowsReq, ...Option) (Stream[WorkflowEvent], error)` | `workflows:run` |
| `POST /v1/workflows/chat` (SSE) | `client.Workflows.Chat.Stream(ctx, *WorkflowsChatStreamReq, ...Option) (Stream[ChatEvent], error)` | `workflows:run` |
| `POST /v1/workflows/chat/clear` | `client.Workflows.Chat.Clear(ctx, *ClearChatContextReq) (*ClearChatContextResp, error)` | `workflows:run` |
| `GET /v1/datasets` | `client.Datasets.List(ctx, *ListDatasetsReq) (NumberPaged[Dataset], error)` | `datasets:read` |
| `POST /v1/datasets/retrieval` | `client.Datasets.Retrieve(ctx, *RetrieveDatasetsReq) (*RetrieveDatasetsResp, error)` | `datasets:retrieve` |
| `GET /v1/datasets/{dataset_id}/versions` | `client.Datasets.ListVersions(ctx, *ListDatasetVersionsReq) (*ListDatasetVersionsResp, error)` | `datasets:read` |

## Streaming Runs, Run Histories, and Resume

### Streaming runs (`Runs.Stream`)

Always `defer stream.Close()` after checking the initial `err`. `Recv()` returns `io.EOF` on normal end of stream. Unlike Python, **Go's `Recv()` yields the `Done` event** before returning `io.EOF` on the next call:

```go
import (
	"errors"
	"io"

	newcoze "github.com/newcoze/newcoze-go"
)

stream, err := client.Workflows.Runs.Stream(ctx, &newcoze.RunWorkflowsReq{
	WorkflowID: workflowID, // published workflow ID (string)
	Parameters: map[string]any{"query": "Stream the warranty policy"},
})
// Check err here FIRST: pre-stream errors (400/401/403/404) are returned here with stream == nil,
// even when WithRaiseOnError(false) is passed!
if err != nil {
	return err
}
defer stream.Close()

for {
	ev, err := stream.Recv()
	if errors.Is(err, io.EOF) {
		break
	}
	if err != nil {
		// Default raiseOnError=true: SSE Error events surface here as *newcoze.Error
		return err
	}

	switch ev.Event {
	case newcoze.WorkflowEventTypeMessage: // "Message"
		if ev.Message != nil {
			fmt.Printf("[%s] %s\n", ev.Message.NodeTitle, ev.Message.Content)
		}
	case newcoze.WorkflowEventTypeInterrupt: // "Interrupt"
		if ev.Interrupt != nil && ev.Interrupt.InterruptData != nil {
			fmt.Println("interrupted, event_id =", ev.Interrupt.InterruptData.EventID)
		}
	case newcoze.WorkflowEventTypeDone: // "Done"
		if ev.DebugURL != nil {
			fmt.Println("done, debug_url =", ev.DebugURL.URL)
		}
	}
}
```

### Run histories (`Runs.Histories.Retrieve`)

Query `GET /v1/workflows/{workflow_id}/run_histories/{execute_id}` using **`client.Workflows.Runs.Histories.Retrieve`**. In Go the response slice field is named **`Histories`** (not `Data`) and holds **0..1** elements (`len(hist.Histories) == 0` while pending/empty):

```go
hist, err := client.Workflows.Runs.Histories.Retrieve(ctx, &newcoze.RetrieveWorkflowsRunsHistoriesReq{
	WorkflowID: workflowID, // path parameter {workflow_id}
	ExecuteID:  executeID,  // path parameter {execute_id}
})
if err != nil {
	return err
}
for _, h := range hist.Histories {
	// h.ExecuteStatus is "Running" | "Success" | "Fail" | "Interrupted"
	// h.RunMode: 0 = sync, 1 = stream, 2 = async
	// h.Input / h.Output are JSON strings; h.CreateTime / h.UpdateTime are Unix SECONDS
	fmt.Printf("status=%s run_mode=%d output=%s debug=%s\n",
		h.ExecuteStatus, h.RunMode, h.Output, h.DebugURL)
}
```

### Interrupt and resume (`Runs.Resume` / `Runs.StreamResume`)

`resume_data` must be a **JSON string** (or plain text for question interrupts depending on interrupt type — for input nodes use a JSON object string). Required fields on `ResumeRunWorkflowsReq`: `WorkflowID`, `EventID`, `ResumeData`, `InterruptType`:

```go
// From a sync run: intr := runResp.InterruptData
// From a stream:   save ev.Interrupt.InterruptData on WorkflowEventTypeInterrupt
resumeData := `{"reason":"device not charging"}` // JSON string; keys must match RequiredParameters

resumed, err := client.Workflows.Runs.Resume(ctx, &newcoze.ResumeRunWorkflowsReq{
	WorkflowID:    workflowID,
	EventID:       intr.EventID,
	ResumeData:    resumeData,
	InterruptType: intr.Type, // e.g. 5 for input node, 2 for question node
})
if err != nil {
	return err
}
fmt.Println("resumed execute_id:", resumed.ExecuteID, "data:", resumed.Data)
```

For streaming resume, call `client.Workflows.Runs.StreamResume(ctx, &newcoze.ResumeRunWorkflowsReq{...}, opts...)` and consume `Recv()` until `io.EOF` (an interrupted stream may end without a `Done` event).

## Chatflows (Streaming Only)

Only pass **chatflow IDs** (`workflow_mode == "chatflow"`). Calling `Chat.Stream` with a regular workflow ID returns a `*newcoze.Error` from `Chat.Stream(...)` itself (`stream == nil`, pre-stream error). Requires scope `workflows:run`.

```go
var conversationID string

// Turn 1: ConversationID is nil — server creates a conversation
s1, err := client.Workflows.Chat.Stream(ctx, &newcoze.WorkflowsChatStreamReq{
	WorkflowID: chatflowID, // published chatflow ID
	Message:    newcoze.NewTextChatMessage("Hello, my name is Lin.", nil),
})
if err != nil {
	return err
}

for {
	ev, err := s1.Recv()
	if errors.Is(err, io.EOF) {
		break
	}
	if err != nil {
		s1.Close()
		return err
	}
	if ev.Chat != nil && ev.Chat.ConversationID != "" {
		conversationID = ev.Chat.ConversationID
	}
	if ev.Event == newcoze.ChatEventConversationMessageDelta && ev.Message != nil {
		if ev.Message.Type == newcoze.MessageTypeAnswer {
			fmt.Print(ev.Message.Content)
		}
	}
}
s1.Close()

// Turn 2: ConversationID is *string — pass &conversationID
s2, err := client.Workflows.Chat.Stream(ctx, &newcoze.WorkflowsChatStreamReq{
	WorkflowID:     chatflowID,
	Message:        newcoze.NewTextChatMessage("What is my name?", nil),
	ConversationID: &conversationID,
})
// ... iterate s2.Recv() the same way, then s2.Close() ...

// Clear context: keeps ConversationID, creates a new SectionID (returned in cleared.ID)
cleared, err := client.Workflows.Chat.Clear(ctx, &newcoze.ClearChatContextReq{
	ConversationID: conversationID,
	WorkflowID:     chatflowID, // optional
})
if err == nil {
	fmt.Println("new section_id =", cleared.ID)
}
```

Notes:
- `WorkflowsChatStreamReq.Message` is `*ChatInputMessage`. Use `newcoze.NewTextChatMessage(text, metaData)` for text or `newcoze.NewObjectsChatMessage(objects, metaData)` for multimodal `object_string` content. `ConversationID` is `*string` (`nil` on the first turn). `Parameters` is `map[string]any` for extra Start node variables besides auto-injected `USER_INPUT`/`CONVERSATION_ID`.
- Loop until `errors.Is(err, io.EOF)` rather than breaking early on `ev.IsDone()` if you disable `raiseOnError`. Do not print both `delta` chunks and `completed` full content. Depending on the End node configuration, `Content` may be a JSON string.

## Knowledge Datasets

```go
topK := 3 // RetrievalSetting.TopK is *int (1..50)
minScore := 0.0 // *float64 (0..1); note hybrid RRF scores are typically ~0.03

resp, err := client.Datasets.Retrieve(ctx, &newcoze.RetrieveDatasetsReq{
	KnowledgeID: datasetID, // string — field name is KnowledgeID (not DatasetID), value is Dataset.DatasetID
	Version:     "latest",  // "latest" (or "" default), "v1.0.0", or "external"; "draft" fails locally
	Query:       "headphone warranty",
	RetrievalSetting: &newcoze.RetrievalSetting{
		TopK: &topK,
		ScoreThreshold: &minScore, // optional; pointer
	},
	SearchType:   newcoze.SearchTypeHybrid, // SearchTypeHybrid | SearchTypeSemantic | SearchTypeFullText
	EnableRerank: false,
})
if err != nil {
	return err
}

// Retrieval success response is FLAT (no outer code/data envelope) and mapped directly:
fmt.Println("resolved version:", resp.Version, "release:", resp.ReleaseID, "logid:", resp.LogID())
for _, r := range resp.Records {
	fmt.Printf("score=%.4f title=%s content=%s\n", r.Score, r.Title, r.Content)
}
```

- `top_k` and `score_threshold` **must be nested inside `RetrievalSetting`** — `RetrieveDatasetsReq` has no top-level `TopK` field (writing one won't even compile, and raw HTTP top-level `top_k` is ignored by the server). Omit `ScoreThreshold` (`nil`) or keep `0` for hybrid search without rerank; non-zero `score_threshold` with explicit `hybrid` and `enable_rerank=false` returns HTTP 400 (`code=105000000`).
- Other dataset methods: `client.Datasets.List(ctx, &newcoze.ListDatasetsReq{PageNum: 1, PageSize: 20})` (iterate via `pager.Next()` / `pager.Current()`) and `client.Datasets.ListVersions(ctx, &newcoze.ListDatasetVersionsReq{DatasetID: datasetID, PageNum: 1, PageSize: 20})` (`DatasetID` must be a numeric string; results in `vers.Versions`, `PublishedAt` in Unix **milliseconds**).

## Client Options and Long-Stream Timeouts

Pass `newcoze.Option` values to `newcoze.NewAPI` (client defaults) or directly to stream methods (`Runs.Stream`, `Runs.StreamResume`, `Chat.Stream`):

| Option | Description |
| --- | --- |
| `WithHttpClient(client HTTPClient)` | Custom HTTP client (`Do(*http.Request) (*http.Response, error)`). Default is `&http.Client{Timeout: 60 * time.Second}`. |
| `WithHeaders(headers http.Header)` | Extra headers sent on requests (`Authorization` is set by auth last). |
| `WithRaiseOnError(raiseOnError bool)` | Controls whether SSE `Error`/`error` events cause `Recv()` to return `*newcoze.Error`. Default `true`. |
| `WithLogLevel(level)` / `WithLogger(logger)` | SDK logging (`LogLevelTrace`/`Debug`/`Info` (default)/`Warn`/`Error`). Mutates package-level logger — set once at startup. |
| `WithEnableLogID(true)` | Sends context value under string key `"K_LOGID"` as the `X-Log-ID` request header. |

### Important: Default 60s `http.Client.Timeout` Cuts Long Streams

Go's `http.Client.Timeout` includes **the entire time spent reading the response body**. The default `60s` therefore aborts any workflow stream or long synchronous run lasting more than 60 seconds, returning a `*url.Error` (`context deadline exceeded (Client.Timeout or context cancellation while reading body)` — **not** `*newcoze.Error`).

For streaming or long-running tasks, disable client-level timeout and use per-call `context` deadlines instead:

```go
httpClient := &http.Client{Timeout: 0} // no whole-body timeout

client := newcoze.NewAPI(
	newcoze.NewTokenAuth(os.Getenv("NEWCOZE_API_TOKEN")),
	baseURL,
	newcoze.WithHttpClient(httpClient),
)

// Control each call's deadline explicitly with context:
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()
stream, err := client.Workflows.Runs.Stream(ctx, &newcoze.RunWorkflowsReq{
	WorkflowID: workflowID,
	Parameters: map[string]any{"query": "Long-running task"},
}, newcoze.WithRaiseOnError(false)) // example of per-stream option
```

### `WithRaiseOnError(false)` semantics

- Only affects **SSE error events after the stream has started**. Pre-stream errors (invalid key, missing scope, unpublished flow, wrong flow type) are still returned as `err` from `Stream(...)` / `StreamResume(...)` / `Chat.Stream(...)` with `stream == nil`.
- When `false`, `Recv()` returns the `Error`/`error` event as a normal `*WorkflowEvent` (`ev.Event == newcoze.WorkflowEventTypeError`) or `*ChatEvent` (`ev.Event == ChatEventError`, `ev.Error` non-nil) and returns `nil` error for that `Recv()` call.

## Error Handling

Business failures (HTTP 200 with `code != 0`, e.g. `305000002`), non-2xx HTTP failures, and client-side validation failures are represented as **`*newcoze.Error`**:

```go
type Error struct {
	Code    int    // HTTP status (400, 401, 403...), business code (305000002...), or 400 for local validation
	Message string
	LogID   string // X-Log-ID header or body logid (empty string "" for local validation before any HTTP request)
}
```

Extract with `newcoze.AsError(err)` or standard `errors.As` (both work through `%w`-wrapped chains):

```go
resp, err := client.Workflows.Retrieve(ctx, &newcoze.RetrieveWorkflowReq{WorkflowID: workflowID})
if err != nil {
	// Method 1: helper
	if apiErr, ok := newcoze.AsError(err); ok {
		fmt.Printf("API error: code=%d msg=%s logid=%s\n", apiErr.Code, apiErr.Message, apiErr.LogID)
	}

	// Method 2: standard errors.As (same result)
	var apiErr *newcoze.Error
	if errors.As(err, &apiErr) {
		// log apiErr.LogID when reporting issues to the Newcoze server team
		return err
	}

	// Not a *newcoze.Error: network errors (*url.Error), timeouts, context cancellation, or io.EOF
	if errors.Is(err, context.DeadlineExceeded) {
		fmt.Println("request timed out (context or http.Client.Timeout):", err)
	}
}
```

| Scenario | Where & what is returned |
| --- | --- |
| Invalid API key (`401`), scope insufficient (`403`), flow unpublished / wrong flow type (`400`), not found (`404`) | Non-stream methods return `err` as `*newcoze.Error`. Stream methods return it from `Stream(...)` with `stream == nil` and never call `Recv()`. |
| Node runtime failure on sync `Runs.Create` / `Runs.Resume` | Server returns HTTP 200 with `code=305000002`; Go SDK checks `code` and returns `*newcoze.Error` (`Code=305000002`) with `LogID`. |
| In-stream `Error` / `error` event | Default: `Recv()` returns `*newcoze.Error` (`Code=305000002` etc.). With `WithRaiseOnError(false)`: `Recv()` yields the event with `err == nil`. |
| Connection refused, DNS failure, `http.Client.Timeout` (60s), `context` cancellation | Standard Go errors (`*url.Error`, `context.DeadlineExceeded`, `context.Canceled`), **not** `*newcoze.Error` — handle with `errors.Is` / `errors.As` for `net.Error`. |

## License

MIT — see [`LICENSE`](./LICENSE).
