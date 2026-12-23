package newcoze

import (
	"context"
	"net/http"
)

// Retrieve retrieves async workflow run history (GET /v1/workflows/:workflow_id/run_histories/:execute_id).
func (r *workflowRunsHistories) Retrieve(ctx context.Context, req *RetrieveWorkflowsRunsHistoriesReq) (*RetrieveWorkflowRunsHistoriesResp, error) {
	request := &RawRequestReq{
		Method: http.MethodGet,
		URL:    "/v1/workflows/:workflow_id/run_histories/:execute_id",
		Body:   req,
	}
	response := new(retrieveWorkflowRunsHistoriesResp)
	err := r.core.rawRequest(ctx, request, response)
	if err != nil {
		return nil, err
	}
	if response.RetrieveWorkflowRunsHistoriesResp == nil {
		response.RetrieveWorkflowRunsHistoriesResp = &RetrieveWorkflowRunsHistoriesResp{}
	}
	response.RetrieveWorkflowRunsHistoriesResp.setHTTPResponse(response.HTTPResponse)
	return response.RetrieveWorkflowRunsHistoriesResp, nil
}

type WorkflowRunMode int

const (
	WorkflowRunModeSynchronous  WorkflowRunMode = 0
	WorkflowRunModeStreaming    WorkflowRunMode = 1
	WorkflowRunModeAsynchronous WorkflowRunMode = 2
)

type WorkflowExecuteStatus string

const (
	WorkflowExecuteStatusSuccess     WorkflowExecuteStatus = "Success"
	WorkflowExecuteStatusRunning     WorkflowExecuteStatus = "Running"
	WorkflowExecuteStatusFail        WorkflowExecuteStatus = "Fail"
	WorkflowExecuteStatusInterrupted WorkflowExecuteStatus = "Interrupted"
)

type RetrieveWorkflowsRunsHistoriesReq struct {
	ExecuteID  string `path:"execute_id" json:"-"`
	WorkflowID string `path:"workflow_id" json:"-"`
}

// RunWorkflowsResp represents response for POST /v1/workflows/run and POST /v1/workflows/resume.
type RunWorkflowsResp struct {
	baseModel
	ExecuteID     string         `json:"execute_id,omitempty"`
	Data          string         `json:"data,omitempty"`
	DebugURL      string         `json:"debug_url,omitempty"`
	Usage         *Usage         `json:"usage,omitempty"`
	InterruptData *InterruptData `json:"interrupt_data,omitempty"`
}

type RetrieveWorkflowRunsHistoriesResp struct {
	baseModel
	Histories []*WorkflowRunHistory `json:"data"`
}

type WorkflowRunHistory struct {
	ExecuteID     string                `json:"execute_id"`
	WorkflowID    string                `json:"workflow_id"`
	ExecuteStatus WorkflowExecuteStatus `json:"execute_status"`
	RunMode       WorkflowRunMode       `json:"run_mode"`
	CreateTime    int64                 `json:"create_time"`
	UpdateTime    int64                 `json:"update_time"`
	Input         string                `json:"input"`
	Output        string                `json:"output"`
	Usage         *Usage                `json:"usage,omitempty"`
	DebugURL      string                `json:"debug_url"`
	ErrorCode     string                `json:"error_code"`
	ErrorMessage  string                `json:"error_message"`
	LogID         string                `json:"logid"`
}

type runWorkflowsResp struct {
	baseResponse
	*RunWorkflowsResp
	HTTPResponse *http.Response `json:"-"`
}

type retrieveWorkflowRunsHistoriesResp struct {
	baseResponse
	*RetrieveWorkflowRunsHistoriesResp
}

type workflowRunsHistories struct {
	core *core
}

func newWorkflowRunsHistories(core *core) *workflowRunsHistories {
	return &workflowRunsHistories{
		core: core,
	}
}
