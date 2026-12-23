package newcoze

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkflowRuns(t *testing.T) {
	t.Run("create sync run POST /v1/workflows/run", func(t *testing.T) {
		runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/v1/workflows/run", req.URL.Path)
			return mockResponse(http.StatusOK, &runWorkflowsResp{
				RunWorkflowsResp: &RunWorkflowsResp{
					ExecuteID: "exec-1",
					Data:      `{"output":"ok"}`,
					Usage:     &Usage{InputCount: 10, OutputCount: 20, TokenCount: 30},
				},
			})
		})))

		resp, err := runs.Create(context.Background(), &RunWorkflowsReq{
			WorkflowID: "wf-1",
			Parameters: map[string]any{"city": "Hangzhou"},
		})
		require.NoError(t, err)
		assert.Equal(t, "exec-1", resp.ExecuteID)
		assert.Equal(t, `{"output":"ok"}`, resp.Data)
		require.NotNil(t, resp.Usage)
		assert.Equal(t, 30, resp.Usage.TokenCount)
	})

	t.Run("resume non-streaming POST /v1/workflows/resume", func(t *testing.T) {
		runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/v1/workflows/resume", req.URL.Path)
			return mockResponse(http.StatusOK, &runWorkflowsResp{
				RunWorkflowsResp: &RunWorkflowsResp{
					ExecuteID: "exec-2",
					Data:      `{"resumed":true}`,
				},
			})
		})))

		resp, err := runs.Resume(context.Background(), &ResumeRunWorkflowsReq{
			WorkflowID:    "wf-1",
			EventID:       "exec-1/ev-1",
			ResumeData:    "Alice",
			InterruptType: 2,
		})
		require.NoError(t, err)
		assert.Equal(t, "exec-2", resp.ExecuteID)
		assert.Equal(t, `{"resumed":true}`, resp.Data)
	})

	t.Run("stream run POST /v1/workflows/stream_run", func(t *testing.T) {
		sseBody := strings.Join([]string{
			"id: 0",
			"event: Message",
			`data: {"content":"hello","content_type":"text","node_title":"End","node_seq_id":"0","node_is_finish":true}`,
			"",
			"id: 1",
			"event: Done",
			`data: {"debug_url":"https://example.com/debug"}`,
			"",
		}, "\n")

		runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/v1/workflows/stream_run", req.URL.Path)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader(sseBody)),
			}, nil
		})))

		stream, err := runs.Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "wf-1"})
		require.NoError(t, err)
		defer stream.Close()

		ev1, err := stream.Recv()
		require.NoError(t, err)
		assert.Equal(t, WorkflowEventTypeMessage, ev1.Event)
		assert.Equal(t, "hello", ev1.Message.Content)

		ev2, err := stream.Recv()
		require.NoError(t, err)
		assert.Equal(t, WorkflowEventTypeDone, ev2.Event)
		assert.True(t, ev2.IsDone())
	})

	t.Run("stream resume POST /v1/workflows/stream_resume", func(t *testing.T) {
		sseBody := strings.Join([]string{
			"id: 0",
			"event: Done",
			`data: {"debug_url":"https://example.com/debug"}`,
			"",
		}, "\n")

		runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/v1/workflows/stream_resume", req.URL.Path)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader(sseBody)),
			}, nil
		})))

		stream, err := runs.StreamResume(context.Background(), &ResumeRunWorkflowsReq{
			WorkflowID:    "wf-1",
			EventID:       "exec-1/ev-1",
			ResumeData:    "yes",
			InterruptType: 2,
		})
		require.NoError(t, err)
		defer stream.Close()

		ev, err := stream.Recv()
		require.NoError(t, err)
		assert.Equal(t, WorkflowEventTypeDone, ev.Event)
	})
}
