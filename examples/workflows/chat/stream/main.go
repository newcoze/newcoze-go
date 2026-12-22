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
		coze.WithHttpClient(&http.Client{Timeout: 5 * time.Minute}),
	)

	ctx := context.Background()
	stream, err := cozeCli.Workflows.Chat.Stream(ctx, &coze.WorkflowsChatStreamReq{
		WorkflowID: workflowID,
		Message:    coze.NewTextChatMessage("What can you do?", nil),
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
		if event.Event == coze.ChatEventConversationMessageDelta && event.Message != nil {
			fmt.Print(event.Message.Content)
		}
		if event.IsDone() {
			break
		}
	}

	if conversationID != "" {
		cleared, err := cozeCli.Workflows.Chat.Clear(ctx, &coze.ClearChatContextReq{
			ConversationID: conversationID,
			WorkflowID:     workflowID,
		})
		if err == nil {
			fmt.Printf("Cleared context, new section_id=%s\n", cleared.ID)
		}
	}
}
