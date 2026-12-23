package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/newcoze/newcoze-go"
)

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
		IsAsync:    true, // if you want the workflow runs asynchronously, you must set isAsync to true.
	}

	resp, err := client.Workflows.Runs.Create(ctx, req)
	if err != nil {
		fmt.Println("Error running workflow:", err)
		return
	}
	fmt.Println("Start async workflow runs:", resp.ExecuteID)
	fmt.Println(resp.LogID())

	executeID := resp.ExecuteID
	isFinished := false

	for !isFinished {
		historyResp, err := client.Workflows.Runs.Histories.Retrieve(ctx, &newcoze.RetrieveWorkflowsRunsHistoriesReq{
			WorkflowID: workflowID,
			ExecuteID:  executeID,
		})
		if err != nil {
			fmt.Println("Error retrieving history:", err)
			return
		}
		fmt.Println(historyResp)
		fmt.Println(historyResp.LogID())

		history := historyResp.Histories[0]
		switch history.ExecuteStatus {
		case newcoze.WorkflowExecuteStatusFail:
			fmt.Println("Workflow runs failed, reason:", history.ErrorMessage)
			isFinished = true
		case newcoze.WorkflowExecuteStatusRunning:
			fmt.Println("Workflow runs is running")
			time.Sleep(time.Second)
		default:
			fmt.Println("Workflow runs success:", history.Output)
			isFinished = true
		}
	}
}
