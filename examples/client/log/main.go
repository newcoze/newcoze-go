package main

import (
	"context"
	"fmt"
	"os"

	"github.com/coze-dev/coze-go"
)

func main() {
	token := os.Getenv("COZE_API_TOKEN")
	authCli := coze.NewTokenAuth(token)
	cozeCli := coze.NewCozeAPI(authCli, coze.WithBaseURL(os.Getenv("COZE_API_BASE")))

	ctx := context.Background()
	workflowID := os.Getenv("COZE_WORKFLOW_ID")

	wfResp, err := cozeCli.Workflows.Runs.Create(ctx, &coze.RunWorkflowsReq{
		WorkflowID: workflowID,
	})
	if err != nil {
		fmt.Printf("Error running workflow: %v\n", err)
		return
	}
	fmt.Printf("Workflow run log ID: %s\n", wfResp.Response().LogID())
}
