package newcoze

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

// Stream executes a chatflow with SSE streaming response (POST /v1/workflows/chat).
// By default, encountering an SSE error event causes Recv to return a non-nil *Error;
// pass WithRaiseOnError(false) to receive error events as regular stream items instead.
func (r *workflowsChat) Stream(ctx context.Context, req *WorkflowsChatStreamReq, opts ...Option) (Stream[ChatEvent], error) {
	request := &RawRequestReq{
		Method: http.MethodPost,
		URL:    "/v1/workflows/chat",
		Body:   req,
	}
	response := new(workflowsChatResp)
	err := r.client.rawRequest(ctx, request, response)
	if err != nil {
		return nil, err
	}
	return newStream(ctx, r.client, response.HTTPResponse, parseChatEvent, opts...), nil
}

// Clear clears conversation context for a chatflow by creating a new section_id (POST /v1/workflows/chat/clear).
func (r *workflowsChat) Clear(ctx context.Context, req *ClearChatContextReq) (*ClearChatContextResp, error) {
	request := &RawRequestReq{
		Method: http.MethodPost,
		URL:    "/v1/workflows/chat/clear",
		Body:   req,
	}
	response := new(clearChatContextResp)
	err := r.client.rawRequest(ctx, request, response)
	if err != nil {
		return nil, err
	}
	if response.Data == nil {
		response.Data = &ClearChatContextResp{}
	}
	response.Data.setHTTPResponse(response.HTTPResponse)
	return response.Data, nil
}

// SuggestReplyInfo configures suggested follow-up replies.
type SuggestReplyInfo struct {
	SuggestReplyMode        int32  `json:"suggest_reply_mode,omitempty"`
	CustomizedSuggestPrompt string `json:"customized_suggest_prompt,omitempty"`
}

// WorkflowsChatStreamReq represents request for POST /v1/workflows/chat.
type WorkflowsChatStreamReq struct {
	WorkflowID       string            `json:"workflow_id"`
	Message          *ChatInputMessage `json:"message"`
	ConversationID   *string           `json:"conversation_id,omitempty"`
	Parameters       map[string]any    `json:"parameters,omitempty"`
	WorkflowVersion  string            `json:"workflow_version,omitempty"`
	ExecuteMode      string            `json:"execute_mode,omitempty"`
	SuggestReplyInfo *SuggestReplyInfo `json:"suggest_reply_info,omitempty"`
}

// ClearChatContextReq represents request for POST /v1/workflows/chat/clear.
type ClearChatContextReq struct {
	ConversationID string `json:"conversation_id"`
	WorkflowID     string `json:"workflow_id,omitempty"`
}

// ClearChatContextResp represents response data for POST /v1/workflows/chat/clear.
type ClearChatContextResp struct {
	baseModel
	ID             string `json:"id"`
	ConversationID string `json:"conversation_id"`
	WorkflowID     string `json:"workflow_id"`
}

type clearChatContextResp struct {
	baseResponse
	Data *ClearChatContextResp `json:"data"`
}

type ChatStatus string

const (
	ChatStatusCreated        ChatStatus = "created"
	ChatStatusInProgress     ChatStatus = "in_progress"
	ChatStatusCompleted      ChatStatus = "completed"
	ChatStatusFailed         ChatStatus = "failed"
	ChatStatusRequiresAction ChatStatus = "requires_action"
	ChatStatusCancelled      ChatStatus = "canceled"
)

type ChatEventType string

const (
	ChatEventConversationChatCreated        ChatEventType = "conversation.chat.created"
	ChatEventConversationChatInProgress     ChatEventType = "conversation.chat.in_progress"
	ChatEventConversationMessageDelta       ChatEventType = "conversation.message.delta"
	ChatEventConversationMessageCompleted   ChatEventType = "conversation.message.completed"
	ChatEventConversationChatCompleted      ChatEventType = "conversation.chat.completed"
	ChatEventConversationChatFailed         ChatEventType = "conversation.chat.failed"
	ChatEventConversationChatRequiresAction ChatEventType = "conversation.chat.requires_action"
	ChatEventError                          ChatEventType = "error"
	ChatEventDone                           ChatEventType = "done"
)

type Chat struct {
	ID             string            `json:"id"`
	ConversationID string            `json:"conversation_id"`
	WorkflowID     string            `json:"workflow_id"`
	SectionID      string            `json:"section_id"`
	ExecuteID      string            `json:"execute_id,omitempty"`
	CreatedAt      int64             `json:"created_at,omitempty"`
	CompletedAt    int64             `json:"completed_at,omitempty"`
	FailedAt       int64             `json:"failed_at,omitempty"`
	MetaData       map[string]string `json:"meta_data,omitempty"`
	LastError      *ChatError        `json:"last_error,omitempty"`
	Status         ChatStatus        `json:"status"`
	Usage          *Usage            `json:"usage,omitempty"`
}

type ChatError struct {
	Code     int    `json:"code"`
	Msg      string `json:"msg"`
	DebugURL string `json:"debug_url,omitempty"`
	LogID    string `json:"logid,omitempty"`
}

type WorkflowDebug struct {
	DebugUrl string `json:"debug_url"`
}

type ChatEvent struct {
	Event         ChatEventType  `json:"event"`
	Chat          *Chat          `json:"chat,omitempty"`
	Message       *Message       `json:"message,omitempty"`
	Error         *ChatError     `json:"error,omitempty"`
	WorkflowDebug *WorkflowDebug `json:"workflow_debug,omitempty"`
}

func doParseChatEvent(eventLine map[string]string) (*ChatEvent, error) {
	eventType := ChatEventType(eventLine["event"])
	data := eventLine["data"]
	switch eventType {
	case ChatEventDone:
		if data != "" && data != "[DONE]" && data != `"[DONE]"` {
			workflowDebug := &WorkflowDebug{}
			if err := json.Unmarshal([]byte(data), workflowDebug); err != nil {
				logger.Warnf(context.Background(), "workflow.done unmarshal WorkflowDebug failed, msg=%s, err=%s", data, err)
				return &ChatEvent{Event: eventType}, nil
			}
			return &ChatEvent{Event: eventType, WorkflowDebug: workflowDebug}, nil
		}
		return &ChatEvent{Event: eventType}, nil
	case ChatEventError:
		type chatErrorPayload struct {
			Code         int    `json:"code"`
			Msg          string `json:"msg"`
			ErrorCode    int    `json:"error_code"`
			ErrorMessage string `json:"error_message"`
			DebugURL     string `json:"debug_url"`
			LogID        string `json:"logid"`
		}
		var payload chatErrorPayload
		if err := json.Unmarshal([]byte(data), &payload); err != nil {
			payload = chatErrorPayload{Msg: strings.TrimSpace(data)}
		}
		code := payload.Code
		if code == 0 && payload.ErrorCode != 0 {
			code = payload.ErrorCode
		}
		msg := payload.Msg
		if msg == "" {
			msg = payload.ErrorMessage
		}
		return &ChatEvent{
			Event: eventType,
			Error: &ChatError{Code: code, Msg: msg, DebugURL: payload.DebugURL, LogID: payload.LogID},
		}, nil
	case ChatEventConversationMessageDelta, ChatEventConversationMessageCompleted:
		message := &Message{}
		if err := json.Unmarshal([]byte(data), message); err != nil {
			return nil, err
		}
		return &ChatEvent{Event: eventType, Message: message}, nil
	case ChatEventConversationChatCreated, ChatEventConversationChatInProgress, ChatEventConversationChatCompleted, ChatEventConversationChatFailed, ChatEventConversationChatRequiresAction:
		chat := &Chat{}
		if err := json.Unmarshal([]byte(data), chat); err != nil {
			return nil, err
		}
		return &ChatEvent{Event: eventType, Chat: chat}, nil
	default:
		return &ChatEvent{Event: eventType}, nil
	}
}

func (c *ChatEvent) IsDone() bool {
	return c.Event == ChatEventDone || c.Event == ChatEventError
}

type workflowsChatResp struct {
	baseResponse
	HTTPResponse *http.Response `json:"-"`
}

func parseChatEvent(ctx context.Context, core *core, lineBytes []byte, reader *bufio.Reader) (*ChatEvent, bool, error) {
	line := strings.TrimRight(string(lineBytes), "\r")
	if strings.HasPrefix(line, "event:") {
		event := strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		core.Log(ctx, LogLevelDebug, "receive chat event, event: %s", event)
		dataLine, err := readSSELine(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, false, nil
			}
			return nil, false, err
		}
		if !strings.HasPrefix(dataLine, "data:") {
			return nil, false, nil
		}
		data := strings.TrimSpace(strings.TrimPrefix(dataLine, "data:"))
		core.Log(ctx, LogLevelDebug, "receive chat event, data: %s", data)

		eventData, err := doParseChatEvent(map[string]string{
			"event": event,
			"data":  data,
		})
		if err != nil {
			return nil, false, err
		}
		return eventData, eventData.Event == ChatEventDone, nil
	}
	return nil, false, nil
}

type workflowsChat struct {
	client *core
}

func newWorkflowsChat(core *core) *workflowsChat {
	return &workflowsChat{
		client: core,
	}
}
