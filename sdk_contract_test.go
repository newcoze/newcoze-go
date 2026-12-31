package newcoze

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetrieveDatasetsRespLogIDAndResponse(t *testing.T) {
	ds := newDatasets(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
		resp, err := mockResponse(http.StatusOK, &RetrieveDatasetsResp{
			KnowledgeID: "1000001",
			Version:     "latest",
			Records:     []*RetrievedRecord{},
		})
		resp.Header.Set(httpLogIDKey, "retrieve-logid-123")
		return resp, err
	})))

	r, err := ds.Retrieve(context.Background(), &RetrieveDatasetsReq{KnowledgeID: "1000001", Query: "hello"})
	require.NoError(t, err)
	assert.Equal(t, "retrieve-logid-123", r.LogID())
	require.NotNil(t, r.Response())
	assert.Equal(t, "retrieve-logid-123", r.Response().LogID())
}

func TestLocalValidationReturnsAPIError(t *testing.T) {
	calls := 0
	c := newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		return mockResponse(http.StatusOK, &listDatasetsResp{})
	}))
	ds := newDatasets(c)

	cases := []struct {
		name string
		fn   func() error
	}{
		{"retrieve nil req", func() error { _, err := ds.Retrieve(context.Background(), nil); return err }},
		{"retrieve empty query", func() error {
			_, err := ds.Retrieve(context.Background(), &RetrieveDatasetsReq{KnowledgeID: "1", Query: " "})
			return err
		}},
		{"retrieve draft", func() error {
			_, err := ds.Retrieve(context.Background(), &RetrieveDatasetsReq{KnowledgeID: "1", Query: "q", Version: "draft"})
			return err
		}},
		{"versions non-numeric id", func() error {
			_, err := ds.ListVersions(context.Background(), &ListDatasetVersionsReq{DatasetID: "abc"})
			return err
		}},
		{"empty base url", func() error {
			c2 := newCore(&clientOption{client: &http.Client{Transport: newMockTransport(func(req *http.Request) (*http.Response, error) {
				return nil, errors.New("should not call http")
			})}, baseURL: "", auth: NewTokenAuth("t")})
			_, err := newDatasets(c2).Retrieve(context.Background(), &RetrieveDatasetsReq{KnowledgeID: "1", Query: "q"})
			return err
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.fn()
			require.Error(t, err)
			var apiErr *Error
			require.True(t, errors.As(err, &apiErr), "expected *Error, got %T", err)
			assert.Equal(t, CodeInvalidParameter, apiErr.Code)
			assert.NotEmpty(t, apiErr.Message)
		})
	}
	assert.Equal(t, 0, calls, "local validation must not send HTTP requests")
}

func TestWorkflowStreamSSEErrorRaiseContract(t *testing.T) {
	sseErrBody := strings.Join([]string{
		"id: 0",
		"event: Message",
		`data: {"content":"partial"}`,
		"",
		"id: 1",
		"event: Error",
		`data: {"error_code":305000002,"error_message":"node boom","debug_url":"http://example.com/debug"}`,
		"",
		"id: 2",
		"event: Done",
		`data: {}`,
		"",
	}, "\n")

	newRuns := func() *workflowRuns {
		return newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			h := http.Header{}
			h.Set("Content-Type", "text/event-stream")
			h.Set(httpLogIDKey, "sse-logid-999")
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     h,
				Body:       io.NopCloser(strings.NewReader(sseErrBody)),
			}, nil
		})))
	}

	t.Run("default raises *Error from Recv", func(t *testing.T) {
		st, err := newRuns().Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "wf-1"})
		require.NoError(t, err)
		defer st.Close()

		ev, err := st.Recv()
		require.NoError(t, err)
		assert.Equal(t, WorkflowEventTypeMessage, ev.Event)

		ev, err = st.Recv()
		require.Error(t, err)
		assert.Nil(t, ev)
		var apiErr *Error
		require.True(t, errors.As(err, &apiErr))
		assert.Equal(t, 305000002, apiErr.Code)
		assert.Equal(t, "node boom", apiErr.Message)
		assert.Equal(t, "sse-logid-999", apiErr.LogID)

		_, err = st.Recv()
		assert.Equal(t, io.EOF, err)
	})

	t.Run("WithRaiseOnError(false) yields Error item", func(t *testing.T) {
		st, err := newRuns().Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "wf-1"}, WithRaiseOnError(false))
		require.NoError(t, err)
		defer st.Close()

		_, err = st.Recv()
		require.NoError(t, err)
		ev, err := st.Recv()
		require.NoError(t, err)
		require.NotNil(t, ev.Error)
		assert.Equal(t, WorkflowEventTypeError, ev.Event)
		assert.Equal(t, 305000002, ev.Error.ErrorCode)
	})

	t.Run("StreamResume default raises and client-level option honored", func(t *testing.T) {
		c := newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			h := http.Header{}
			h.Set("Content-Type", "text/event-stream")
			h.Set(httpLogIDKey, "resume-logid")
			return &http.Response{StatusCode: http.StatusOK, Header: h, Body: io.NopCloser(strings.NewReader(sseErrBody))}, nil
		}))
		st, err := newWorkflowRun(c).StreamResume(context.Background(), &ResumeRunWorkflowsReq{WorkflowID: "wf-1"})
		require.NoError(t, err)
		defer st.Close()
		_, _ = st.Recv()
		_, err = st.Recv()
		require.Error(t, err)
		var apiErr *Error
		require.True(t, errors.As(err, &apiErr))
		assert.Equal(t, "resume-logid", apiErr.LogID)

		stOff := newStream(context.Background(), c, &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
			Body:       io.NopCloser(strings.NewReader("id: 1\nevent: Error\ndata: {\"error_code\":7,\"error_message\":\"x\"}\n\n")),
		}, parseWorkflowEvent, WithRaiseOnError(false))
		defer stOff.Close()
		ev, err := stOff.Recv()
		require.NoError(t, err)
		assert.Equal(t, 7, ev.Error.ErrorCode)
	})
}

func TestChatStreamSSEErrorRaiseContract(t *testing.T) {
	sseBody := strings.Join([]string{
		"event: conversation.message.delta",
		`data: {"id":"m1","content":"hi"}`,
		"",
		"event: error",
		`data: {"code":4001,"msg":"chat failed","debug_url":"http://example.com/d"}`,
		"",
	}, "\n")

	newChat := func() *workflowsChat {
		return newWorkflowsChat(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			h := http.Header{}
			h.Set("Content-Type", "text/event-stream")
			h.Set(httpLogIDKey, "chat-logid-1")
			return &http.Response{StatusCode: http.StatusOK, Header: h, Body: io.NopCloser(strings.NewReader(sseBody))}, nil
		})))
	}

	t.Run("default raises *Error", func(t *testing.T) {
		st, err := newChat().Stream(context.Background(), &WorkflowsChatStreamReq{WorkflowID: "wf-c"})
		require.NoError(t, err)
		defer st.Close()
		_, err = st.Recv()
		require.NoError(t, err)
		ev, err := st.Recv()
		require.Error(t, err)
		assert.Nil(t, ev)
		var apiErr *Error
		require.True(t, errors.As(err, &apiErr))
		assert.Equal(t, 4001, apiErr.Code)
		assert.Equal(t, "chat failed", apiErr.Message)
		assert.Equal(t, "chat-logid-1", apiErr.LogID)
	})

	t.Run("WithRaiseOnError(false) yields error event item", func(t *testing.T) {
		st, err := newChat().Stream(context.Background(), &WorkflowsChatStreamReq{WorkflowID: "wf-c"}, WithRaiseOnError(false))
		require.NoError(t, err)
		defer st.Close()
		_, err = st.Recv()
		require.NoError(t, err)
		ev, err := st.Recv()
		require.NoError(t, err)
		assert.Equal(t, ChatEventError, ev.Event)
		require.NotNil(t, ev.Error)
		assert.Equal(t, 4001, ev.Error.Code)
		assert.Equal(t, "chat failed", ev.Error.Msg)
		_, err = st.Recv()
		assert.Equal(t, io.EOF, err)
	})
}

func TestStreamPreHTTPErrorNon2xxJSON(t *testing.T) {
	runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
		h := http.Header{"Content-Type": []string{"application/json; charset=utf-8"}}
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Header:     h,
			Body:       io.NopCloser(strings.NewReader(`{"code":400,"msg":"workflow 123 not published","detail":{"logid":"detail-log-1"}}`)),
		}, nil
	})))
	st, err := runs.Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "123"})
	require.Error(t, err)
	assert.Nil(t, st)
	var apiErr *Error
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, 400, apiErr.Code)
	assert.Equal(t, "workflow 123 not published", apiErr.Message)
	assert.Equal(t, "detail-log-1", apiErr.LogID)

	// Workflow Error event without id: and without header logid falls back to data logid.
	t.Run("workflow error frame without id uses payload logid", func(t *testing.T) {
		runsNoID := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			body := "event: Error\ndata: {\"error_code\":305000009,\"error_message\":\"no id frame\",\"logid\":\"payload-lg-1\"}\n"
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		})))
		st, err := runsNoID.Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "wf-noid"})
		require.NoError(t, err)
		defer st.Close()
		_, err = st.Recv()
		require.Error(t, err)
		var apiErr *Error
		require.True(t, errors.As(err, &apiErr))
		assert.Equal(t, 305000009, apiErr.Code)
		assert.Equal(t, "no id frame", apiErr.Message)
		assert.Equal(t, "payload-lg-1", apiErr.LogID)
	})

	// WithRaiseOnError(false) on chat yields both error and trailing done events.
	t.Run("chat WithRaiseOnError false yields trailing done", func(t *testing.T) {
		body := "id: 1\nevent: error\ndata: {\"code\":4002,\"msg\":\"bad node\",\"logid\":\"chat-lg-2\"}\n\nevent: done\ndata: {}\n\n"
		ch := newWorkflowsChat(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		})))
		st, err := ch.Stream(context.Background(), &WorkflowsChatStreamReq{WorkflowID: "wf-c"}, WithRaiseOnError(false))
		require.NoError(t, err)
		defer st.Close()
		ev1, err := st.Recv()
		require.NoError(t, err)
		assert.Equal(t, ChatEventError, ev1.Event)
		assert.Equal(t, "chat-lg-2", ev1.Error.LogID)
		ev2, err := st.Recv()
		require.NoError(t, err)
		assert.Equal(t, ChatEventDone, ev2.Event)
		_, err = st.Recv()
		assert.Equal(t, io.EOF, err)
	})

	// Client-wide WithRaiseOnError(false) via NewAPI is honored by Stream.
	t.Run("NewAPI WithRaiseOnError false client-wide", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("id: 1\nevent: Error\ndata: {\"error_code\":7,\"error_message\":\"x\"}\n\n"))
		}))
		defer srv.Close()
		cli := NewAPI(NewTokenAuth("t"), srv.URL, WithRaiseOnError(false))
		st, err := cli.Workflows.Runs.Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "wf"})
		require.NoError(t, err)
		defer st.Close()
		ev, err := st.Recv()
		require.NoError(t, err)
		assert.Equal(t, 7, ev.Error.ErrorCode)
	})

	// Non-JSON non-2xx still returns *Error with HTTP status code.
	runs2 := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusForbidden,
			Header:     http.Header{"Content-Type": []string{"text/plain"}},
			Body:       io.NopCloser(strings.NewReader("forbidden by gateway")),
		}, nil
	})))
	_, err = runs2.Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "123"})
	require.Error(t, err)
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, 403, apiErr.Code)
	assert.Equal(t, "forbidden by gateway", apiErr.Message)
}
