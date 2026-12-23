package newcoze

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkflowRunsHistoriesRetrieve(t *testing.T) {
	histories := newWorkflowRunsHistories(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
		assert.Equal(t, http.MethodGet, req.Method)
		assert.Equal(t, "/v1/workflows/wf-1/run_histories/exec-9", req.URL.Path)
		return mockResponse(http.StatusOK, &retrieveWorkflowRunsHistoriesResp{
			RetrieveWorkflowRunsHistoriesResp: &RetrieveWorkflowRunsHistoriesResp{
				Histories: []*WorkflowRunHistory{
					{
						ExecuteID:     "exec-9",
						WorkflowID:    "wf-1",
						ExecuteStatus: WorkflowExecuteStatusSuccess,
						RunMode:       WorkflowRunModeAsynchronous,
						Output:        `{"result":"done"}`,
						Usage:         &Usage{InputCount: 12, OutputCount: 8, TokenCount: 20},
					},
				},
			},
		})
	})))

	resp, err := histories.Retrieve(context.Background(), &RetrieveWorkflowsRunsHistoriesReq{
		WorkflowID: "wf-1",
		ExecuteID:  "exec-9",
	})
	require.NoError(t, err)
	require.Len(t, resp.Histories, 1)
	assert.Equal(t, "exec-9", resp.Histories[0].ExecuteID)
	assert.Equal(t, WorkflowExecuteStatusSuccess, resp.Histories[0].ExecuteStatus)
	assert.Equal(t, 20, resp.Histories[0].Usage.TokenCount)
}
