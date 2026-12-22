package coze

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkflowsListAndRetrieve(t *testing.T) {
	t.Run("list workflows GET /v1/workflows", func(t *testing.T) {
		wf := newWorkflows(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodGet, req.Method)
			assert.Equal(t, "/v1/workflows", req.URL.Path)
			assert.Equal(t, "chatflow", req.URL.Query().Get("workflow_mode"))
			assert.Equal(t, "published_online", req.URL.Query().Get("publish_status"))
			assert.Equal(t, "1", req.URL.Query().Get("page_num"))
			assert.Equal(t, "20", req.URL.Query().Get("page_size"))
			assert.Empty(t, req.URL.Query().Get("workspace_id"))

			return mockResponse(http.StatusOK, &listWorkflowResp{
				Data: &ListWorkflowResp{
					HasMore: false,
					Items: []*WorkflowInfo{
						{
							WorkflowID:    "7507120000000000001",
							WorkflowName:  "customer_support",
							WorkflowMode:  WorkflowModeChatflow,
							LatestVersion: "v0.0.1",
						},
					},
				},
			})
		})))

		pager, err := wf.List(context.Background(), &ListWorkflowReq{
			WorkflowMode:  ptr(WorkflowModeChatflow),
			PublishStatus: ptr(PublishStatusPublishedOnline),
		})
		require.NoError(t, err)
		require.Len(t, pager.Items(), 1)
		assert.Equal(t, "7507120000000000001", pager.Items()[0].WorkflowID)
		assert.Equal(t, WorkflowModeChatflow, pager.Items()[0].WorkflowMode)
	})

	t.Run("retrieve workflow GET /v1/workflows/:workflow_id", func(t *testing.T) {
		wf := newWorkflows(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodGet, req.Method)
			assert.Equal(t, "/v1/workflows/7507120000000000001", req.URL.Path)
			assert.Equal(t, "true", req.URL.Query().Get("include_input_output"))

			return mockResponse(http.StatusOK, &retrieveWorkflowResp{
				Data: &RetrieveWorkflowResp{
					WorkflowDetail: &WorkflowInfo{
						WorkflowID:   "7507120000000000001",
						WorkflowName: "weather_query",
						WorkflowMode: WorkflowModeWorkflow,
					},
					Input: &WorkflowInputSchema{
						Parameters: map[string]*ParameterSchema{
							"city": {Type: "string", Required: true, Description: "city name"},
						},
					},
					Output: &WorkflowOutputSchema{
						TerminatePlan: "return_variables",
					},
				},
			})
		})))

		resp, err := wf.Retrieve(context.Background(), &RetrieveWorkflowReq{
			WorkflowID:         "7507120000000000001",
			IncludeInputOutput: ptr(true),
		})
		require.NoError(t, err)
		require.NotNil(t, resp.WorkflowDetail)
		assert.Equal(t, "weather_query", resp.WorkflowDetail.WorkflowName)
		require.NotNil(t, resp.Input)
		assert.Equal(t, "string", resp.Input.Parameters["city"].Type)
	})
}
