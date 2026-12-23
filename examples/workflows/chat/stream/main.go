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
		newcoze.WithHttpClient(&http.Client{Timeout: 5 * time.Minute}),
	)

	ctx := context.Background()
	stream, err := client.Workflows.Chat.Stream(ctx, &newcoze.WorkflowsChatStreamReq{
		WorkflowID: workflowID,
		Message:    newcoze.NewTextChatMessage("What can you do?", nil),
	})
	if err != nil {
		fmt.Printf("Error starting chatflow: %v\n", err)
		return
	}
	defer stream.Close()

	var conversationID string
	for {
		event, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			fmt.Println("\nStream finished")
			break
		}
		if err != nil {
			fmt.Printf("Stream error: %v\n", err)
			break
		}
		if event.Chat != nil && event.Chat.ConversationID != "" {
			conversationID = event.Chat.ConversationID
		}
		if event.Event == newcoze.ChatEventConversationMessageDelta && event.Message != nil {
			fmt.Print(event.Message.Content)
		}
		if event.IsDone() {
			break
		}
	}

	if conversationID != "" {
		cleared, err := client.Workflows.Chat.Clear(ctx, &newcoze.ClearChatContextReq{
			ConversationID: conversationID,
			WorkflowID:     workflowID,
		})
		if err == nil {
			fmt.Printf("Cleared context, new section_id=%s\n", cleared.ID)
		}
	}
}
