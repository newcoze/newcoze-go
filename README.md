# Coze Go API SDK

[![codecov](https://codecov.io/github/coze-dev/coze-go/graph/badge.svg?token=UXitaQ0wp7)](https://codecov.io/github/coze-dev/coze-go)

## Introduction

The Coze API SDK for Go is a powerful tool designed to seamlessly integrate Coze's open APIs into your Go projects.

Key Features:
- Full support for Coze open APIs and authentication APIs
- Both synchronous and streaming API calls
- Optimized streaming APIs with io.Reader interface
- Optimized list APIs with Iterator interface
- Simple and idiomatic Go API design

## Installation

```bash
go get github.com/coze-dev/coze-go
```

## Usage

### Examples

| Example                       | File                                                                                    |
|-------------------------------|-----------------------------------------------------------------------------------------|
| pat auth                      | [pat_example.go](examples/auth/token/main.go)                                           |
| oauth by web code             | [web_oauth_example.go](examples/auth/web_oauth/main.go)                                 |
| oauth by jwt flow             | [jwt_oauth_example.go](examples/auth/jwt_oauth/main.go)                                 |
| oauth by pkce flow            | [pkce_oauth_example.go](examples/auth/pkce_oauth/main.go)                               |
| oauth by device flow          | [device_oauth_example.go](examples/auth/device_oauth/main.go)                           |
| handle auth exception         | [handle_auth_exception_example.go](examples/auth/error/main.go)                         |
| audio live retrieve           | [audio_live_retrieve_example.go](examples/audio/live/retrieve/main.go)                  |
| non-stream workflow run       | [non_stream_workflow_run_example.go](examples/workflows/runs/create/main.go)            |
| stream workflow run           | [stream_workflow_run_example.go](examples/workflows/runs/stream/main.go)                |
| stream workflow chat          | [stream_workflow_chat_example.go](examples/workflows/chat/stream/main.go)               |
| async workflow run            | [async_workflow_run_example.go](examples/workflows/runs/async_run/main.go)              |
| conversation                  | [conversation_example.go](examples/conversations/crud/main.go)                          |
| list conversation             | [list_conversation_example.go](examples/conversations/list/main.go)                     |
| workspace                     | [list_workspace_example.go](examples/workspaces/list/main.go)                           |
| create update delete message  | [create_update_delete_message_example.go](examples/conversations/messages/crud/main.go) |
| list message                  | [list_message_example.go](examples/conversations/messages/list/main.go)                 |
| create update delete document | [create_update_delete_document_example.go](examples/datasets/documents/crud/main.go)    |
| list documents                | [list_documents_example.go](examples/datasets/documents/list/main.go)                   |
| initial client                | [init_client_example.go](examples/client/init/main.go)                                  |
| how to handle error           | [handle_error_example.go](examples/client/error/main.go)                                |
| get response log id           | [log_example.go](examples/client/log/main.go)                                           |

### Initialize the Coze Client 

To get started, visit https://www.coze.com/open/oauth/pats (or https://www.coze.cn/open/oauth/pats for the CN environment).

Create a new token by clicking "Add Token". Configure the token name, expiration time, and required permissions. Click OK to generate your personal access token.

Important: Store your personal access token securely to prevent unauthorized access.

```go
func main() {
    // Get an access_token through personal access token or oauth.
    token := os.Getenv("COZE_API_TOKEN")
    authCli := coze.NewTokenAuth(token)
    
    /*
     * The default access is api.coze.com, but if you need to access api.coze.cn
     * please use baseUrl to configure the API endpoint to access
     */
    baseURL := os.Getenv("COZE_API_BASE")
    cozeCli := coze.NewCozeAPI(authCli, coze.WithBaseURL(baseURL))
}
```

### Workflow Chat

Use `cozeCli.Workflows.Chat.Stream()` with a Space-bound API key and `workflow_id` to start a streaming workflow chat session:

```go
func main() {
    // ... initialize client as above ...

    ctx := context.Background()
    workflowID := os.Getenv("COZE_WORKFLOW_ID")
    req := &coze.WorkflowsChatStreamReq{
        WorkflowID: workflowID,
        AdditionalMessages: []*coze.Message{
            coze.BuildUserQuestionText("What can you do?", nil),
        },
        Parameters: map[string]any{
            "name": "John",
        },
    }

    resp, err := cozeCli.Workflows.Chat.Stream(ctx, req)
    if err != nil {
        fmt.Println("Error starting stream:", err)
        return
    }
    defer resp.Close()

    for {
        event, err := resp.Recv()
        if errors.Is(err, io.EOF) {
            fmt.Println("Stream finished")
            break
        }
        if err != nil {
            fmt.Println(err)
            break
        }

        if event.Event == coze.ChatEventConversationMessageDelta {
            fmt.Print(event.Message.Content)
        } else if event.Event == coze.ChatEventConversationChatCompleted {
            fmt.Printf("Token usage:%d\n", event.Chat.Usage.TokenCount)
        } else if event.Event == coze.ChatEventDone {
            fmt.Printf("debug_url: %s\n", event.WorkflowDebug.DebugUrl)
        }
    }
}
```

### Files

```go
func main() {
    // ... initialize client as above ...
    
    ctx := context.Background()
    filePath := os.Getenv("FILE_PATH")
    
    // Upload file
    uploadResp, err := cozeCli.Files.Upload(ctx, coze.NewUploadFilesReqWithPath(filePath))
    if err != nil {
        fmt.Println("Error uploading file:", err)
        return
    }
    fileInfo := uploadResp.FileInfo
    
    // Wait for file processing
    time.Sleep(time.Second)
    
    // Retrieve file
    retrievedResp, err := cozeCli.Files.Retrieve(ctx, &coze.RetrieveFilesReq{
        FileID: fileInfo.ID,
    })
    if err != nil {
        fmt.Println("Error retrieving file:", err)
        return
    }
    fmt.Println(retrievedResp.FileInfo)
}
```

### Pagination

The SDK provides an iterator interface for handling paginated results:

```go
func main() {
    // ... initialize client as above ...
    
    ctx := context.Background()
    datasetID, _ := strconv.ParseInt(os.Getenv("DATASET_ID"), 10, 64)
    
    // Use iterator to automatically retrieve next page
    documents, err := cozeCli.Datasets.Documents.List(ctx, &coze.ListDatasetsDocumentsReq{
        Size: 1,
        DatasetID: datasetID,
    })
    if err != nil {
        fmt.Println("Error fetching documents:", err)
        return
    }
    
    for documents.Next() {
        fmt.Println(documents.Current())
    }
    
    fmt.Println("has_more:", documents.HasMore())
}
```

### Error Handling

The SDK uses Go's standard error handling patterns. All API calls return an error value that should be checked:

```go
resp, err := cozeCli.Workflows.Runs.Create(ctx, req)
if err != nil {
    if cozeErr, ok := coze.AsCozeError(err); ok {
    // Handle Coze API error
    fmt.Printf("Coze API error: %s (code: %d)\n", cozeErr.Message, cozeErr.Code)
    return
    }
}
``` 