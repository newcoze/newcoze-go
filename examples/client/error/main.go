package main

import (
	"context"
	"fmt"
	"os"

	"github.com/newcoze/newcoze-go"
)

func main() {
	token := os.Getenv("NEWCOZE_API_TOKEN")
	authCli := newcoze.NewTokenAuth(token)
	client := newcoze.NewAPI(authCli, os.Getenv("NEWCOZE_API_BASE"))

	ctx := context.Background()
	_, err := client.Workflows.Retrieve(ctx, &newcoze.RetrieveWorkflowReq{
		WorkflowID: "invalid_workflow_id",
	})
	if err != nil {
		if apiErr, ok := newcoze.AsError(err); ok {
			fmt.Printf("API error: %s (code: %d, logid: %s)\n", apiErr.Message, apiErr.Code, apiErr.LogID)
			return
		}
		fmt.Printf("Other error: %v\n", err)
	}
}
