package main

import (
	"context"
	"fmt"
	"os"

	"github.com/coze-dev/coze-go"
)

// This examples demonstrates how to get response log ID from different API calls.
func main() {
	// Get an access_token through personal access token or oauth.
	token := os.Getenv("COZE_API_TOKEN")
	authCli := coze.NewTokenAuth(token)

	// Init the Coze client through the access_token.
	cozeCli := coze.NewCozeAPI(authCli, coze.WithBaseURL(os.Getenv("COZE_API_BASE"))) // coze.WithLogger() The developer can set the logger to print the log.
	// coze.WithLogLevel(log.LogDebug) The developer can set the log level.

	ctx := context.Background()
	conversationID := os.Getenv("CONVERSATION_ID")
	workflowID := os.Getenv("COZE_WORKFLOW_ID")

	// Example 1: Get log ID from conversation retrieve API
	convResp, err := cozeCli.Conversations.Retrieve(ctx, &coze.RetrieveConversationsReq{
		ConversationID: conversationID,
	})
	if err != nil {
		fmt.Printf("Error retrieving conversation: %v\n", err)
		return
	}
	fmt.Printf("Conversation retrieve log ID: %s\n", convResp.Response().LogID())

	// Example 2: Get log ID from workflow run API
	wfResp, err := cozeCli.Workflows.Runs.Create(ctx, &coze.RunWorkflowsReq{
		WorkflowID: workflowID,
	})
	if err != nil {
		fmt.Printf("Error running workflow: %v\n", err)
		return
	}
	fmt.Printf("Workflow run log ID: %s\n", wfResp.Response().LogID())

	// Example 3: Get log ID from file upload API
	file, err := os.Open(os.Getenv("FILE_PATH"))
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	fileResp, err := cozeCli.Files.Upload(ctx, &coze.UploadFilesReq{File: file})
	if err != nil {
		fmt.Printf("Error uploading file: %v\n", err)
		return
	}
	fmt.Printf("File upload log ID: %s\n", fileResp.Response().LogID())
}
