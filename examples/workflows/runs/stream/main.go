package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/coze-dev/coze-go"
)

func main() {
	token := os.Getenv("COZE_API_TOKEN")
	workflowID := os.Getenv("COZE_WORKFLOW_ID")
	authCli := coze.NewTokenAuth(token)

	cozeCli := coze.NewCozeAPI(authCli,
		coze.WithBaseURL(os.Getenv("COZE_API_BASE")),
		coze.WithHttpClient(&http.Client{Timeout: 20 * time.Minute}),
	)

	ctx := context.Background()
	stream, err := cozeCli.Workflows.Runs.Stream(ctx, &coze.RunWorkflowsReq{
		WorkflowID: workflowID,
		Parameters: map[string]any{"query": "hello"},
	})
	if err != nil {
		fmt.Println("Error starting stream:", err)
		return
	}
	handleEvents(ctx, stream, cozeCli, workflowID)
}

func handleEvents(ctx context.Context, stream coze.Stream[coze.WorkflowEvent], cozeCli coze.CozeAPI, workflowID string) {
	defer stream.Close()
	for {
		event, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			fmt.Println("Stream finished")
			return
		}
		if err != nil {
			fmt.Println("Stream error:", err)
			return
		}
		switch event.Event {
		case coze.WorkflowEventTypeMessage:
			fmt.Print(event.Message.Content)
		case coze.WorkflowEventTypeInterrupt:
			resumeStream, err := cozeCli.Workflows.Runs.StreamResume(ctx, &coze.ResumeRunWorkflowsReq{
				WorkflowID:    workflowID,
				EventID:       event.Interrupt.InterruptData.EventID,
				ResumeData:    "continue",
				InterruptType: event.Interrupt.InterruptData.Type,
			})
			if err != nil {
				fmt.Println("Error resuming stream:", err)
				return
			}
			handleEvents(ctx, resumeStream, cozeCli, workflowID)
		case coze.WorkflowEventTypeError:
			fmt.Printf("Workflow error: code=%d msg=%s\n", event.Error.ErrorCode, event.Error.ErrorMessage)
		case coze.WorkflowEventTypeDone:
			fmt.Println("\nDone")
			return
		}
	}
}
