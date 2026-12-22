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
	_, err := cozeCli.Workflows.Retrieve(ctx, &coze.RetrieveWorkflowReq{
		WorkflowID: "invalid_workflow_id",
	})
	if err != nil {
		if cozeErr, ok := coze.AsCozeError(err); ok {
			fmt.Printf("API error: %s (code: %d, logid: %s)\n", cozeErr.Message, cozeErr.Code, cozeErr.LogID)
			return
		}
		fmt.Printf("Other error: %v\n", err)
	}
}
