package main

import (
	"context"
	"fmt"
	"os"

	"github.com/newcoze/newcoze-go"
)

// This examples describes how to use the workflow interface to chats.
func main() {
	// Get an access_token through personal access token or oauth.
	token := os.Getenv("NEWCOZE_API_TOKEN")
	authCli := newcoze.NewTokenAuth(token)

	// Init the Newcoze client through the access_token.
	client := newcoze.NewAPI(authCli, os.Getenv("NEWCOZE_API_BASE"))

	ctx := context.Background()
	workflowID := os.Getenv("WORKFLOW_ID")

	// if your workflow need input params, you can send them by map
	data := map[string]interface{}{
		"date": "param values",
	}

	req := &newcoze.RunWorkflowsReq{
		WorkflowID: workflowID,
		Parameters: data,
		IsAsync:    true,
	}

	resp, err := client.Workflows.Runs.Create(ctx, req)
	if err != nil {
		fmt.Println("Error running workflow:", err)
		return
	}
	fmt.Println(resp)
	fmt.Println(resp.LogID())
}
