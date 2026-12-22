package coze

import (
	"context"
	"net/http"
)

// List lists workflows and chatflows in the API key's workspace (GET /v1/workflows).
func (r *workflows) List(ctx context.Context, req *ListWorkflowReq) (NumberPaged[WorkflowInfo], error) {
	if req == nil {
		req = &ListWorkflowReq{}
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}
	if req.PageNum == 0 {
		req.PageNum = 1
	}
	return NewNumberPaged(
		func(request *pageRequest) (*pageResponse[WorkflowInfo], error) {
			resp := new(listWorkflowResp)
			err := r.core.rawRequest(ctx, &RawRequestReq{
				Method: http.MethodGet,
				URL:    "/v1/workflows",
				Body:   req.toReq(request),
			}, resp)
			if err != nil {
				return nil, err
			}
			var items []*WorkflowInfo
			var hasMore bool
			if resp.Data != nil {
				items = resp.Data.Items
				hasMore = resp.Data.HasMore
			}
			return &pageResponse[WorkflowInfo]{
				response: resp.HTTPResponse,
				HasMore:  hasMore,
				Data:     items,
				LogID:    resp.HTTPResponse.LogID(),
			}, nil
		}, req.PageSize, req.PageNum)
}

// Retrieve retrieves workflow/chatflow detail and optional input/output schemas (GET /v1/workflows/:workflow_id).
func (r *workflows) Retrieve(ctx context.Context, req *RetrieveWorkflowReq) (*RetrieveWorkflowResp, error) {
	response := new(retrieveWorkflowResp)
	err := r.core.rawRequest(ctx, &RawRequestReq{
		Method: http.MethodGet,
		URL:    "/v1/workflows/:workflow_id",
		Body:   req,
	}, response)
	if err != nil {
		return nil, err
	}
	if response.Data == nil {
		response.Data = &RetrieveWorkflowResp{}
	}
	response.Data.setHTTPResponse(response.HTTPResponse)
	return response.Data, nil
}

type ListWorkflowReq struct {
	WorkflowMode  *WorkflowMode  `query:"workflow_mode" json:"-"`
	PublishStatus *PublishStatus `query:"publish_status" json:"-"`
	PageNum       int            `query:"page_num" json:"-"`
	PageSize      int            `query:"page_size" json:"-"`
}

type RetrieveWorkflowReq struct {
	WorkflowID         string `path:"workflow_id" json:"-"`
	IncludeInputOutput *bool  `query:"include_input_output" json:"-"`
	IsDebug            *bool  `query:"is_debug" json:"-"`
}

type WorkflowMode string

const (
	WorkflowModeWorkflow WorkflowMode = "workflow"
	WorkflowModeChatflow WorkflowMode = "chatflow"
)

type PublishStatus string

const (
	PublishStatusALL              PublishStatus = "all"
	PublishStatusPublishedOnline  PublishStatus = "published_online"
	PublishStatusUnpublishedDraft PublishStatus = "unpublished_draft"
)

type WorkflowInfo struct {
	WorkflowID    string       `json:"workflow_id"`
	WorkflowName  string       `json:"workflow_name"`
	WorkflowMode  WorkflowMode `json:"workflow_mode"`
	Description   string       `json:"description"`
	IconURL       string       `json:"icon_url"`
	LatestVersion string       `json:"latest_version"`
	CreatedAt     int64        `json:"created_at"`
	UpdatedAt     int64        `json:"updated_at"`
}

type ParameterSchema struct {
	Type         string                      `json:"type"`
	Required     bool                        `json:"required"`
	Description  string                      `json:"description,omitempty"`
	DefaultValue any                         `json:"default_value,omitempty"`
	Properties   map[string]*ParameterSchema `json:"properties,omitempty"`
	Items        *ParameterSchema            `json:"items,omitempty"`
}

type WorkflowInputSchema struct {
	Parameters map[string]*ParameterSchema `json:"parameters"`
}

type WorkflowOutputSchema struct {
	TerminatePlan string                      `json:"terminate_plan"`
	Parameters    map[string]*ParameterSchema `json:"parameters,omitempty"`
	Content       string                      `json:"content,omitempty"`
}

type RetrieveWorkflowResp struct {
	baseModel
	WorkflowDetail *WorkflowInfo         `json:"workflow_detail"`
	Input          *WorkflowInputSchema  `json:"input,omitempty"`
	Output         *WorkflowOutputSchema `json:"output,omitempty"`
	ChatFlowRole   map[string]any        `json:"chat_flow_role,omitempty"`
}

type ListWorkflowResp struct {
	HasMore bool            `json:"has_more"`
	Items   []*WorkflowInfo `json:"items"`
}

type listWorkflowResp struct {
	baseResponse
	Data *ListWorkflowResp `json:"data"`
}

type retrieveWorkflowResp struct {
	baseResponse
	Data *RetrieveWorkflowResp `json:"data"`
}

func (r ListWorkflowReq) toReq(request *pageRequest) *ListWorkflowReq {
	return &ListWorkflowReq{
		WorkflowMode:  r.WorkflowMode,
		PublishStatus: r.PublishStatus,
		PageNum:       request.PageNum,
		PageSize:      request.PageSize,
	}
}

type workflows struct {
	core *core
	Runs *workflowRuns
	Chat *workflowsChat
}

func newWorkflows(core *core) *workflows {
	return &workflows{
		core: core,
		Runs: newWorkflowRun(core),
		Chat: newWorkflowsChat(core),
	}
}
