package newcoze

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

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

func TestStreamPerCallOptionsForwarded(t *testing.T) {
	var seenHeaders []string
	c := newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
		seenHeaders = append(seenHeaders, req.Header.Get("X-Custom-Trace"))
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
			Body:       io.NopCloser(strings.NewReader("event: Done\ndata: {}\n\n")),
		}, nil
	}))
	h := http.Header{"X-Custom-Trace": []string{"trace-123"}}

	st1, err := newWorkflowRun(c).Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "wf"}, WithHeaders(h))
	require.NoError(t, err)
	_ = st1.Close()

	st2, err := newWorkflowRun(c).StreamResume(context.Background(), &ResumeRunWorkflowsReq{WorkflowID: "wf"}, WithHeaders(h))
	require.NoError(t, err)
	_ = st2.Close()

	st3, err := newWorkflowsChat(c).Stream(context.Background(), &WorkflowsChatStreamReq{WorkflowID: "wf"}, WithHeaders(h))
	require.NoError(t, err)
	_ = st3.Close()

	assert.Equal(t, []string{"trace-123", "trace-123", "trace-123"}, seenHeaders)
}

func TestStreamSSEErrorCodeZeroFallsBackToMinusOne(t *testing.T) {
	t.Run("workflow Error with code 0", func(t *testing.T) {
		runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader("event: Error\ndata: {\"error_code\":0,\"error_message\":\"zero code\"}\n\n")),
			}, nil
		})))
		st, err := runs.Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "wf"})
		require.NoError(t, err)
		defer st.Close()
		_, err = st.Recv()
		require.Error(t, err)
		var apiErr *Error
		require.True(t, errors.As(err, &apiErr))
		assert.Equal(t, -1, apiErr.Code)
		assert.Equal(t, "zero code", apiErr.Message)
	})

	t.Run("chat error with code 0", func(t *testing.T) {
		ch := newWorkflowsChat(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader("event: error\ndata: {\"code\":0,\"msg\":\"chat zero\"}\n\n")),
			}, nil
		})))
		st, err := ch.Stream(context.Background(), &WorkflowsChatStreamReq{WorkflowID: "wf"})
		require.NoError(t, err)
		defer st.Close()
		_, err = st.Recv()
		require.Error(t, err)
		var apiErr *Error
		require.True(t, errors.As(err, &apiErr))
		assert.Equal(t, -1, apiErr.Code)
		assert.Equal(t, "chat zero", apiErr.Message)
	})
}

func TestSSEBlockAccumulationWithCommentsAndInterleavedFields(t *testing.T) {
	t.Run("workflow SSE comments and retry lines preserved", func(t *testing.T) {
		body := ": keepalive\n\nretry: 3000\nevent: Message\nid: 7\ndata: {\"content\":\"ok\"}\n\n"
		runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		})))
		st, err := runs.Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "wf"})
		require.NoError(t, err)
		defer st.Close()
		ev, err := st.Recv()
		require.NoError(t, err)
		assert.Equal(t, 7, ev.ID)
		assert.Equal(t, WorkflowEventTypeMessage, ev.Event)
		require.NotNil(t, ev.Message)
		assert.Equal(t, "ok", ev.Message.Content)
	})

	t.Run("chat SSE comments and id before event", func(t *testing.T) {
		body := ": comment\nid: 5\nevent: conversation.message.delta\ndata: {\"content\":\"hello\"}\n\n"
		ch := newWorkflowsChat(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		})))
		st, err := ch.Stream(context.Background(), &WorkflowsChatStreamReq{WorkflowID: "wf"})
		require.NoError(t, err)
		defer st.Close()
		ev, err := st.Recv()
		require.NoError(t, err)
		assert.Equal(t, ChatEventConversationMessageDelta, ev.Event)
		require.NotNil(t, ev.Message)
		assert.Equal(t, "hello", ev.Message.Content)
	})
}

func TestStreamHTTP200JSONErrorFallbackToDetailLogID(t *testing.T) {
	st := newStream(context.Background(), newCore(&clientOption{}), &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"code":4000,"msg":"biz error","detail":{"logid":"json-detail-log-99"}}`)),
	}, parseWorkflowEvent)
	defer st.Close()
	_, err := st.Recv()
	require.Error(t, err)
	var apiErr *Error
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, 4000, apiErr.Code)
	assert.Equal(t, "biz error", apiErr.Message)
	assert.Equal(t, "json-detail-log-99", apiErr.LogID)
}

func TestNon2xxUTF8SafeTruncation(t *testing.T) {
	longUTF8 := strings.Repeat("错误", 300) // 600 runes, 1800 bytes
	runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusBadGateway,
			Header:     http.Header{"Content-Type": []string{"text/plain; charset=utf-8"}},
			Body:       io.NopCloser(strings.NewReader(longUTF8)),
		}, nil
	})))
	_, err := runs.Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "wf"})
	require.Error(t, err)
	var apiErr *Error
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, 502, apiErr.Code)
	assert.True(t, utf8.ValidString(apiErr.Message))
	assert.Equal(t, 512, len([]rune(apiErr.Message)))
}

func TestWorkflowSSEErrorAliasesAndStringCode(t *testing.T) {
	cases := []struct {
		name      string
		data      string
		wantCode  int
		wantMsg   string
		wantLogID string
	}{
		{
			name:     "code and msg aliases",
			data:     `{"code":4100,"msg":"bad param"}`,
			wantCode: 4100,
			wantMsg:  "bad param",
		},
		{
			name:      "string code with message alias and detail logid",
			data:      `{"code":"4100","message":"bad string code","detail":{"logid":"det-log-1"}}`,
			wantCode:  4100,
			wantMsg:   "bad string code",
			wantLogID: "det-log-1",
		},
		{
			name:     "string error_code",
			data:     `{"error_code":"4200","error_message":"str error_code"}`,
			wantCode: 4200,
			wantMsg:  "str error_code",
		},
		{
			name:     "non-json raw data fallback",
			data:     `plain gateway error`,
			wantCode: -1,
			wantMsg:  "plain gateway error",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sse := "event: Error\ndata: " + tc.data + "\n\n"
			runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
					Body:       io.NopCloser(strings.NewReader(sse)),
				}, nil
			})))
			st, err := runs.Stream(context.Background(), &RunWorkflowsReq{WorkflowID: "wf-alias"})
			require.NoError(t, err)
			defer st.Close()
			_, err = st.Recv()
			require.Error(t, err)
			var apiErr *Error
			require.True(t, errors.As(err, &apiErr))
			assert.Equal(t, tc.wantCode, apiErr.Code)
			assert.Equal(t, tc.wantMsg, apiErr.Message)
			if tc.wantLogID != "" {
				assert.Equal(t, tc.wantLogID, apiErr.LogID)
			}
		})
	}
}

func TestHTTPParseErrorEnvelopeFlexCodeAndAliases(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		body      string
		wantCode  int
		wantMsg   string
		wantLogID string
	}{
		{
			name:      "string code with message alias",
			status:    http.StatusBadRequest,
			body:      `{"code":"4100","message":"string code bad param","detail":{"logid":"lg-http-1"}}`,
			wantCode:  4100,
			wantMsg:   "string code bad param",
			wantLogID: "lg-http-1",
		},
		{
			name:      "string error_code with error_message alias",
			status:    http.StatusUnprocessableEntity,
			body:      `{"error_code":"4201","error_message":"alias error_message","logid":"lg-http-2"}`,
			wantCode:  4201,
			wantMsg:   "alias error_message",
			wantLogID: "lg-http-2",
		},
		{
			name:     "int error_code with error_msg alias",
			status:   http.StatusBadRequest,
			body:     `{"error_code":4202,"error_msg":"alias error_msg"}`,
			wantCode: 4202,
			wantMsg:  "alias error_msg",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: tc.status,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(tc.body)),
				}, nil
			})))
			_, err := runs.Create(context.Background(), &RunWorkflowsReq{WorkflowID: "wf-1"})
			require.Error(t, err)
			var apiErr *Error
			require.True(t, errors.As(err, &apiErr))
			assert.Equal(t, tc.wantCode, apiErr.Code)
			assert.Equal(t, tc.wantMsg, apiErr.Message)
			if tc.wantLogID != "" {
				assert.Equal(t, tc.wantLogID, apiErr.LogID)
			}
		})
	}
}

func TestChatSSEErrorFlexCodeAndAliases(t *testing.T) {
	cases := []struct {
		name      string
		data      string
		wantCode  int
		wantMsg   string
		wantLogID string
	}{
		{
			name:      "string code with message alias and detail logid",
			data:      `{"code":"4100","message":"chat string code","detail":{"logid":"chat-det-1"}}`,
			wantCode:  4100,
			wantMsg:   "chat string code",
			wantLogID: "chat-det-1",
		},
		{
			name:      "string error_code with error_message alias",
			data:      `{"error_code":"4200","error_message":"chat str error_code","logid":"chat-top-2"}`,
			wantCode:  4200,
			wantMsg:   "chat str error_code",
			wantLogID: "chat-top-2",
		},
		{
			name:     "int error_code with error_message",
			data:     `{"error_code":4300,"error_message":"chat int error_code"}`,
			wantCode: 4300,
			wantMsg:  "chat int error_code",
		},
		{
			name:     "non-json raw data fallback",
			data:     `plain chat error`,
			wantCode: -1,
			wantMsg:  "plain chat error",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sse := "event: error\ndata: " + tc.data + "\n\n"
			ch := newWorkflowsChat(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
					Body:       io.NopCloser(strings.NewReader(sse)),
				}, nil
			})))
			st, err := ch.Stream(context.Background(), &WorkflowsChatStreamReq{WorkflowID: "wf-c"})
			require.NoError(t, err)
			defer st.Close()
			_, err = st.Recv()
			require.Error(t, err)
			var apiErr *Error
			require.True(t, errors.As(err, &apiErr))
			assert.Equal(t, tc.wantCode, apiErr.Code)
			assert.Equal(t, tc.wantMsg, apiErr.Message)
			if tc.wantLogID != "" {
				assert.Equal(t, tc.wantLogID, apiErr.LogID)
			}
		})
	}
}

func TestHTTP200JSONStringCodeEnvelope(t *testing.T) {
	t.Run("non-zero string code returns *Error", func(t *testing.T) {
		runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"code":"4000","msg":"bad","detail":{"logid":"lg-200-str"}}`)),
			}, nil
		})))
		_, err := runs.Create(context.Background(), &RunWorkflowsReq{WorkflowID: "wf-1"})
		require.Error(t, err)
		var apiErr *Error
		require.True(t, errors.As(err, &apiErr), "expected *Error, got %T: %v", err, err)
		assert.Equal(t, 4000, apiErr.Code)
		assert.Equal(t, "bad", apiErr.Message)
		assert.Equal(t, "lg-200-str", apiErr.LogID)
	})

	t.Run("zero string code succeeds", func(t *testing.T) {
		runs := newWorkflowRun(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"code":"0","msg":"ok","execute_id":"exec-1","data":"{}"}`)),
			}, nil
		})))
		resp, err := runs.Create(context.Background(), &RunWorkflowsReq{WorkflowID: "wf-1"})
		require.NoError(t, err)
		assert.Equal(t, "exec-1", resp.ExecuteID)
	})
}
