package newcoze

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkflowsChat(t *testing.T) {
	t.Run("stream chat POST /v1/workflows/chat", func(t *testing.T) {
		sseBody := strings.Join([]string{
			"id: 1",
			"event: conversation.chat.created",
			`data: {"id":"chat-1","conversation_id":"conv-1","workflow_id":"wf-chat-1","section_id":"sec-1","status":"created"}`,
			"",
			"id: 2",
			"event: conversation.message.delta",
			`data: {"id":"msg-1","chat_id":"chat-1","conversation_id":"conv-1","workflow_id":"wf-chat-1","role":"assistant","type":"answer","content":"Hello","content_type":"text"}`,
			"",
			"id: 3",
			"event: done",
			`data: {"debug_url":"https://example.com/debug"}`,
			"",
		}, "\n")

		chatClient := newWorkflowsChat(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/v1/workflows/chat", req.URL.Path)

			raw, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			var payload map[string]any
			require.NoError(t, json.Unmarshal(raw, &payload))
			assert.Equal(t, "wf-chat-1", payload["workflow_id"])
			assert.NotContains(t, payload, "additional_messages")
			assert.NotContains(t, payload, "bot_id")
			assert.NotContains(t, payload, "user_id")
			msgObj := payload["message"].(map[string]any)
			assert.Equal(t, "hi", msgObj["content"])

			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader(sseBody)),
			}, nil
		})))

		stream, err := chatClient.Stream(context.Background(), &WorkflowsChatStreamReq{
			WorkflowID: "wf-chat-1",
			Message:    NewTextChatMessage("hi", nil),
		})
		require.NoError(t, err)
		defer stream.Close()

		ev1, err := stream.Recv()
		require.NoError(t, err)
		assert.Equal(t, ChatEventConversationChatCreated, ev1.Event)
		assert.Equal(t, "conv-1", ev1.Chat.ConversationID)
		assert.Equal(t, "wf-chat-1", ev1.Chat.WorkflowID)

		ev2, err := stream.Recv()
		require.NoError(t, err)
		assert.Equal(t, ChatEventConversationMessageDelta, ev2.Event)
		assert.Equal(t, "Hello", ev2.Message.Content)

		ev3, err := stream.Recv()
		require.NoError(t, err)
		assert.Equal(t, ChatEventDone, ev3.Event)
		assert.True(t, ev3.IsDone())
	})

	t.Run("clear context POST /v1/workflows/chat/clear", func(t *testing.T) {
		chatClient := newWorkflowsChat(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/v1/workflows/chat/clear", req.URL.Path)
			return mockResponse(http.StatusOK, &clearChatContextResp{
				Data: &ClearChatContextResp{
					ID:             "sec-2",
					ConversationID: "conv-1",
					WorkflowID:     "wf-chat-1",
				},
			})
		})))

		resp, err := chatClient.Clear(context.Background(), &ClearChatContextReq{
			ConversationID: "conv-1",
			WorkflowID:     "wf-chat-1",
		})
		require.NoError(t, err)
		assert.Equal(t, "sec-2", resp.ID)
		assert.Equal(t, "conv-1", resp.ConversationID)
	})
}
