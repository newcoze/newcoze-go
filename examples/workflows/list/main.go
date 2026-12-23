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
	pager, err := client.Workflows.List(ctx, &newcoze.ListWorkflowReq{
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
