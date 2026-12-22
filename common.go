package coze

// Usage represents token consumption details.
type Usage struct {
	InputCount  int `json:"input_count"`
	OutputCount int `json:"output_count"`
	TokenCount  int `json:"token_count"`
}

// ChatUsage is an alias for Usage.
type ChatUsage = Usage

// InterruptData represents interruption details returned by workflow runs or streams.
type InterruptData struct {
	EventID            string         `json:"event_id"`
	Type               int            `json:"type"`
	Data               string         `json:"data,omitempty"`
	RequiredParameters map[string]any `json:"required_parameters,omitempty"`
}

// ChatInputMessage represents the single-turn user message sent to POST /v1/workflows/chat.
type ChatInputMessage struct {
	Content     string             `json:"content"`
	ContentType MessageContentType `json:"content_type,omitempty"`
	MetaData    map[string]string  `json:"meta_data,omitempty"`
}

// NewTextChatMessage builds a plain text single-turn chat input message.
func NewTextChatMessage(content string, metaData map[string]string) *ChatInputMessage {
	return &ChatInputMessage{
		Content:     content,
		ContentType: MessageContentTypeText,
		MetaData:    metaData,
	}
}

// NewObjectsChatMessage builds a multimodal object_string single-turn chat input message.
func NewObjectsChatMessage(objects []*MessageObjectString, metaData map[string]string) *ChatInputMessage {
	return &ChatInputMessage{
		Content:     mustToJson(objects),
		ContentType: MessageContentTypeObjectString,
		MetaData:    metaData,
	}
}

// Message represents a message returned in chatflow streaming events.
type Message struct {
	ID               string             `json:"id"`
	ChatID           string             `json:"chat_id"`
	ConversationID   string             `json:"conversation_id"`
	WorkflowID       string             `json:"workflow_id"`
	SectionID        string             `json:"section_id"`
	Role             MessageRole        `json:"role"`
	Type             MessageType        `json:"type"`
	Content          string             `json:"content"`
	ReasoningContent string             `json:"reasoning_content,omitempty"`
	ContentType      MessageContentType `json:"content_type"`
	MetaData         map[string]string  `json:"meta_data,omitempty"`
	CreatedAt        int64              `json:"created_at,omitempty"`
	UpdatedAt        int64              `json:"updated_at,omitempty"`
}

// MessageRole represents the role of message sender.
type MessageRole string

const (
	MessageRoleUnknown   MessageRole = "unknown"
	MessageRoleUser      MessageRole = "user"
	MessageRoleAssistant MessageRole = "assistant"
)

func (m MessageRole) String() string {
	return string(m)
}

// MessageType represents the type of message.
type MessageType string

const (
	MessageTypeQuestion     MessageType = "question"
	MessageTypeAnswer       MessageType = "answer"
	MessageTypeFunctionCall MessageType = "function_call"
	MessageTypeToolOutput   MessageType = "tool_output"
	MessageTypeToolResponse MessageType = "tool_response"
	MessageTypeFollowUp     MessageType = "follow_up"
	MessageTypeVerbose      MessageType = "verbose"
	MessageTypeUnknown      MessageType = ""
)

// MessageContentType represents the type of message content.
type MessageContentType string

const (
	MessageContentTypeText         MessageContentType = "text"
	MessageContentTypeObjectString MessageContentType = "object_string"
	MessageContentTypeCard         MessageContentType = "card"
	MessageContentTypeAudio        MessageContentType = "audio"
)

// MessageObjectString represents a multimodal message item.
type MessageObjectString struct {
	Type    MessageObjectStringType `json:"type"`
	Text    string                  `json:"text,omitempty"`
	FileURL string                  `json:"file_url,omitempty"`
}

// MessageObjectStringType represents the type of multimodal message item.
type MessageObjectStringType string

const (
	MessageObjectStringTypeText  MessageObjectStringType = "text"
	MessageObjectStringTypeFile  MessageObjectStringType = "file"
	MessageObjectStringTypeImage MessageObjectStringType = "image"
	MessageObjectStringTypeAudio MessageObjectStringType = "audio"
)

func NewTextMessageObject(text string) *MessageObjectString {
	return &MessageObjectString{
		Type: MessageObjectStringTypeText,
		Text: text,
	}
}

func NewImageMessageObjectByURL(fileURL string) *MessageObjectString {
	return &MessageObjectString{
		Type:    MessageObjectStringTypeImage,
		FileURL: fileURL,
	}
}

func NewFileMessageObjectByURL(fileURL string) *MessageObjectString {
	return &MessageObjectString{
		Type:    MessageObjectStringTypeFile,
		FileURL: fileURL,
	}
}

func NewAudioMessageObjectByURL(fileURL string) *MessageObjectString {
	return &MessageObjectString{
		Type:    MessageObjectStringTypeAudio,
		FileURL: fileURL,
	}
}
