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
	client := coze.NewCozeAPI(authCli, coze.WithBaseURL(os.Getenv("COZE_API_BASE")))

	ctx := context.Background()
	pager, err := client.Workflows.List(ctx, &coze.ListWorkflowReq{
		PageNum:  1,
		PageSize: 20,
	})
	if err != nil {
		fmt.Printf("Error listing workflows: %v\n", err)
		return
	}

	for pager.Next() {
		wf := pager.Current()
		fmt.Printf("Workflow: id=%s name=%s mode=%s version=%s\n", wf.WorkflowID, wf.WorkflowName, wf.WorkflowMode, wf.LatestVersion)
	}
	if err := pager.Err(); err != nil {
		fmt.Printf("Pager error: %v\n", err)
	}
}
