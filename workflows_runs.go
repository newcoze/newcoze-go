package newcoze

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// Create runs a workflow synchronously or asynchronously (POST /v1/workflows/run).
func (r *workflowRuns) Create(ctx context.Context, req *RunWorkflowsReq) (*RunWorkflowsResp, error) {
	request := &RawRequestReq{
		Method: http.MethodPost,
		URL:    "/v1/workflows/run",
		Body:   req,
	}
	response := new(runWorkflowsResp)
	err := r.client.rawRequest(ctx, request, response)
	if err != nil {
		return nil, err
	}
	if response.RunWorkflowsResp == nil {
		response.RunWorkflowsResp = &RunWorkflowsResp{}
	}
	response.RunWorkflowsResp.setHTTPResponse(response.baseResponse.HTTPResponse)
	return response.RunWorkflowsResp, nil
}

// Stream runs a workflow with SSE streaming response (POST /v1/workflows/stream_run).
// By default, encountering an SSE Error event causes Recv to return a non-nil *Error;
// pass WithRaiseOnError(false) to receive Error events as regular stream items instead.
func (r *workflowRuns) Stream(ctx context.Context, req *RunWorkflowsReq, opts ...Option) (Stream[WorkflowEvent], error) {
	request := &RawRequestReq{
		Method: http.MethodPost,
		URL:    "/v1/workflows/stream_run",
		Body:   req,
	}
	response := new(runWorkflowsResp)
	err := r.client.rawRequest(ctx, request, response)
	if err != nil {
		return nil, err
	}
	return newStream(ctx, r.client, response.HTTPResponse, parseWorkflowEvent, opts...), nil
}

// Resume resumes an interrupted workflow non-streaming (POST /v1/workflows/resume).
func (r *workflowRuns) Resume(ctx context.Context, req *ResumeRunWorkflowsReq) (*RunWorkflowsResp, error) {
	request := &RawRequestReq{
		Method: http.MethodPost,
		URL:    "/v1/workflows/resume",
		Body:   req,
	}
	response := new(runWorkflowsResp)
	err := r.client.rawRequest(ctx, request, response)
	if err != nil {
		return nil, err
	}
	if response.RunWorkflowsResp == nil {
		response.RunWorkflowsResp = &RunWorkflowsResp{}
	}
	response.RunWorkflowsResp.setHTTPResponse(response.baseResponse.HTTPResponse)
	return response.RunWorkflowsResp, nil
}

// StreamResume resumes an interrupted workflow with SSE streaming response (POST /v1/workflows/stream_resume).
// By default, encountering an SSE Error event causes Recv to return a non-nil *Error;
// pass WithRaiseOnError(false) to receive Error events as regular stream items instead.
func (r *workflowRuns) StreamResume(ctx context.Context, req *ResumeRunWorkflowsReq, opts ...Option) (Stream[WorkflowEvent], error) {
	request := &RawRequestReq{
		Method: http.MethodPost,
		URL:    "/v1/workflows/stream_resume",
		Body:   req,
	}
	response := new(runWorkflowsResp)
	err := r.client.rawRequest(ctx, request, response)
	if err != nil {
		return nil, err
	}
	return newStream(ctx, r.client, response.HTTPResponse, parseWorkflowEvent, opts...), nil
}

// WorkflowEvent represents an SSE event in a workflow stream.
type WorkflowEvent struct {
	ID        int                     `json:"id"`
	Event     WorkflowEventType       `json:"event"`
	Message   *WorkflowEventMessage   `json:"message,omitempty"`
	Interrupt *WorkflowEventInterrupt `json:"interrupt,omitempty"`
	Error     *WorkflowEventError     `json:"error,omitempty"`
	DebugURL  *WorkflowEventDebugURL  `json:"debug_url,omitempty"`
	Unknown   map[string]string       `json:"unknown,omitempty"`
}

type WorkflowEventDebugURL struct {
	URL string `json:"debug_url"`
}

func (e *WorkflowEvent) IsDone() bool {
	return e.Event == WorkflowEventTypeDone
}

type WorkflowEventError struct {
	ErrorCode    int    `json:"error_code"`
	ErrorMessage string `json:"error_message"`
	DebugURL     string `json:"debug_url,omitempty"`
	LogID        string `json:"logid,omitempty"`
}

type WorkflowEventInterrupt struct {
	InterruptData *InterruptData `json:"interrupt_data"`
	NodeTitle     string         `json:"node_title,omitempty"`
}

type WorkflowEventMessage struct {
	Content      string `json:"content"`
	ContentType  string `json:"content_type,omitempty"`
	NodeID       string `json:"node_id,omitempty"`
	NodeTitle    string `json:"node_title,omitempty"`
	NodeType     string `json:"node_type,omitempty"`
	NodeSeqID    string `json:"node_seq_id,omitempty"`
	NodeIsFinish bool   `json:"node_is_finish,omitempty"`
	Usage        *Usage `json:"usage,omitempty"`
}

type WorkflowEventType string

const (
	WorkflowEventTypeMessage   WorkflowEventType = "Message"
	WorkflowEventTypeError     WorkflowEventType = "Error"
	WorkflowEventTypeDone      WorkflowEventType = "Done"
	WorkflowEventTypeInterrupt WorkflowEventType = "Interrupt"
	WorkflowEventTypePing      WorkflowEventType = "PING"
	WorkflowEventTypeUnknown   WorkflowEventType = "unknown"
)

// RunWorkflowsReq represents request for POST /v1/workflows/run and /v1/workflows/stream_run.
type RunWorkflowsReq struct {
	WorkflowID      string         `json:"workflow_id"`
	Parameters      map[string]any `json:"parameters,omitempty"`
	IsAsync         bool           `json:"is_async,omitempty"`
	WorkflowVersion string         `json:"workflow_version,omitempty"`
}

// ResumeRunWorkflowsReq represents request for POST /v1/workflows/resume and /v1/workflows/stream_resume.
type ResumeRunWorkflowsReq struct {
	WorkflowID    string `json:"workflow_id"`
	EventID       string `json:"event_id"`
	ResumeData    string `json:"resume_data"`
	InterruptType int    `json:"interrupt_type"`
}

func ParseWorkflowEventError(data string) (*WorkflowEventError, error) {
	var err WorkflowEventError
	if uErr := json.Unmarshal([]byte(data), &err); uErr != nil {
		return nil, uErr
	}
	return &err, nil
}

func ParseWorkflowEventInterrupt(data string) (*WorkflowEventInterrupt, error) {
	var interrupt WorkflowEventInterrupt
	if uErr := json.Unmarshal([]byte(data), &interrupt); uErr != nil {
		return nil, uErr
	}
	return &interrupt, nil
}

func parseWorkflowEvent(ctx context.Context, core *core, lineBytes []byte, reader *bufio.Reader) (*WorkflowEvent, bool, error) {
	line := strings.TrimRight(string(lineBytes), "\r")
	id := "0"
	var event string
	if strings.HasPrefix(line, "id:") {
		id = strings.TrimSpace(line[3:])
		core.Log(ctx, LogLevelDebug, "receive workflow event, id: %s", id)
		eventLineRaw, err := readSSELine(reader)
		if err != nil {
			return nil, false, err
		}
		if !strings.HasPrefix(eventLineRaw, "event:") {
			return nil, false, nil
		}
		event = strings.TrimSpace(strings.TrimPrefix(eventLineRaw, "event:"))
	} else if strings.HasPrefix(line, "event:") {
		event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
	} else {
		return nil, false, nil
	}
	core.Log(ctx, LogLevelDebug, "receive workflow event, event: %s", event)
	dataLineRaw, err := readSSELine(reader)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if !strings.HasPrefix(dataLineRaw, "data:") {
		return nil, false, nil
	}
	data := strings.TrimSpace(strings.TrimPrefix(dataLineRaw, "data:"))
	core.Log(ctx, LogLevelDebug, "receive workflow data, data: %s", data)

	eventLine := map[string]string{
		"id":    id,
		"event": event,
		"data":  data,
	}

	eventData, err := doParseWorkflowEvent(eventLine)
	if err != nil {
		return nil, false, err
	}

	return eventData, eventData.IsDone(), nil
}

func parseWorkflowEventMessage(id int, data string) (*WorkflowEvent, error) {
	var message WorkflowEventMessage
	if err := json.Unmarshal([]byte(data), &message); err != nil {
		return nil, err
	}
	return &WorkflowEvent{
		ID:      id,
		Event:   WorkflowEventTypeMessage,
		Message: &message,
	}, nil
}

func parseWorkflowEventInterrupt(id int, data string) (*WorkflowEvent, error) {
	var interrupt WorkflowEventInterrupt
	if err := json.Unmarshal([]byte(data), &interrupt); err != nil {
		return nil, err
	}
	return &WorkflowEvent{
		ID:        id,
		Event:     WorkflowEventTypeInterrupt,
		Interrupt: &interrupt,
	}, nil
}

func parseWorkflowEventError(id int, data string) (*WorkflowEvent, error) {
	var errorEvent WorkflowEventError
	if err := json.Unmarshal([]byte(data), &errorEvent); err != nil {
		errorEvent = WorkflowEventError{ErrorMessage: strings.TrimSpace(data)}
	}
	return &WorkflowEvent{
		ID:    id,
		Event: WorkflowEventTypeError,
		Error: &errorEvent,
	}, nil
}

func parseWorkflowEventDone(id int, data string) (*WorkflowEvent, error) {
	var debugURL WorkflowEventDebugURL
	if data != "" && data != "{}" {
		_ = json.Unmarshal([]byte(data), &debugURL)
	}
	return &WorkflowEvent{
		ID:       id,
		Event:    WorkflowEventTypeDone,
		DebugURL: &debugURL,
	}, nil
}

func parseWorkflowEventPing(id int) (*WorkflowEvent, error) {
	return &WorkflowEvent{
		ID:    id,
		Event: WorkflowEventTypePing,
	}, nil
}

func parseWorkflowEventUnknown(id int, events map[string]string) (*WorkflowEvent, error) {
	return &WorkflowEvent{
		ID:      id,
		Event:   WorkflowEventTypeUnknown,
		Unknown: events,
	}, nil
}

func doParseWorkflowEvent(eventLine map[string]string) (*WorkflowEvent, error) {
	id, _ := strconv.Atoi(eventLine["id"])
	event := WorkflowEventType(eventLine["event"])
	data := eventLine["data"]

	switch event {
	case WorkflowEventTypeMessage:
		return parseWorkflowEventMessage(id, data)
	case WorkflowEventTypeInterrupt:
		return parseWorkflowEventInterrupt(id, data)
	case WorkflowEventTypeError:
		return parseWorkflowEventError(id, data)
	case WorkflowEventTypeDone:
		return parseWorkflowEventDone(id, data)
	case WorkflowEventTypePing:
		return parseWorkflowEventPing(id)
	default:
		return parseWorkflowEventUnknown(id, eventLine)
	}
}

type workflowRuns struct {
	client    *core
	Histories *workflowRunsHistories
}

func newWorkflowRun(core *core) *workflowRuns {
	return &workflowRuns{
		client:    core,
		Histories: newWorkflowRunsHistories(core),
	}
}
