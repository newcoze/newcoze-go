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
	workflowID := os.Getenv("NEWCOZE_WORKFLOW_ID")

	wfResp, err := client.Workflows.Runs.Create(ctx, &newcoze.RunWorkflowsReq{
		WorkflowID: workflowID,
	})
	if err != nil {
		fmt.Printf("Error running workflow: %v\n", err)
		return
	}
	fmt.Printf("Workflow run log ID: %s\n", wfResp.Response().LogID())
}
