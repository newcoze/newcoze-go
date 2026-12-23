package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/newcoze/newcoze-go"
)

func main() {
	token := os.Getenv("NEWCOZE_API_TOKEN")
	workflowID := os.Getenv("NEWCOZE_WORKFLOW_ID")
	authCli := newcoze.NewTokenAuth(token)

	client := newcoze.NewAPI(authCli, os.Getenv("NEWCOZE_API_BASE"),
		newcoze.WithHttpClient(&http.Client{Timeout: 20 * time.Minute}),
	)

	ctx := context.Background()
	stream, err := client.Workflows.Runs.Stream(ctx, &newcoze.RunWorkflowsReq{
		WorkflowID: workflowID,
		Parameters: map[string]any{"query": "hello"},
	})
	if err != nil {
		fmt.Println("Error starting stream:", err)
		return
	}
	handleEvents(ctx, stream, client, workflowID)
}

func handleEvents(ctx context.Context, stream newcoze.Stream[newcoze.WorkflowEvent], client newcoze.API, workflowID string) {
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
		case newcoze.WorkflowEventTypeMessage:
			fmt.Print(event.Message.Content)
		case newcoze.WorkflowEventTypeInterrupt:
			resumeStream, err := client.Workflows.Runs.StreamResume(ctx, &newcoze.ResumeRunWorkflowsReq{
				WorkflowID:    workflowID,
				EventID:       event.Interrupt.InterruptData.EventID,
				ResumeData:    "continue",
				InterruptType: event.Interrupt.InterruptData.Type,
			})
			if err != nil {
				fmt.Println("Error resuming stream:", err)
				return
			}
			handleEvents(ctx, resumeStream, client, workflowID)
		case newcoze.WorkflowEventTypeError:
			fmt.Printf("Workflow error: code=%d msg=%s\n", event.Error.ErrorCode, event.Error.ErrorMessage)
		case newcoze.WorkflowEventTypeDone:
			fmt.Println("\nDone")
			return
		}
	}
}
