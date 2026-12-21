package coze

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
)

// IWebSocketEvent websocket 事件接口
type IWebSocketEvent interface {
	GetEventType() WebSocketEventType
	GetID() string
	GetDetail() *EventDetail
}

// WebSocketClientErrorEvent represents an client error event
// seq:common:1
type WebSocketClientErrorEvent struct {
	baseWebSocketEvent
	Data error `json:"data,omitempty"`
}

// WebSocketClosedEvent represents an closed event
// seq:common:2
type WebSocketClosedEvent struct {
	baseWebSocketEvent
}

// WebSocketErrorEvent represents an error event
// seq:common:3
type WebSocketErrorEvent struct {
	baseWebSocketEvent
	Data *Error `json:"data,omitempty"`
}

// v1/audio/speech req

// WebSocketSpeechUpdateEvent 流式输入文字
//
// 流式向服务端提交文字的片段。
// docs: https://www.coze.cn/open/docs/developer_guides/tts_event#0ba93be3
// seq:v1/audio/speech:req:1
type WebSocketSpeechUpdateEvent struct {
	baseWebSocketEvent
	Data *WebSocketSpeechUpdateEventData `json:"data,omitempty"`
}

// WebSocketSpeechUpdateEventData contains speech update configuration
type WebSocketSpeechUpdateEventData struct {
	// 输出音频格式。
	OutputAudio *WebSocketOutputAudio `json:"output_audio,omitempty"`
}

// WebSocketAudioLimitConfig configures audio limits
type WebSocketAudioLimitConfig struct {
	// 周期的时长，单位为秒。例如设置为 10 秒，则以 10 秒作为一个周期。
	Period *int `json:"period,omitempty"`
	// 周期内，最大返回包数量。
	MaxFrameNum *int `json:"max_frame_num,omitempty"`
}

// WebSocketInputAudio configuration for audio input
type WebSocketInputAudio struct {
	// 输入音频的格式，支持 pcm、wav、ogg。默认为 wav。
	Format *string `json:"format,omitempty"`
	// 输入音频的编码，支持 pcm、opus、g711a、g711u。默认为 pcm。如果音频编码格式为 g711a 或 g711u，format 请设置为 pcm。
	Codec *string `json:"codec,omitempty"`
	// 输入音频的采样率，默认是 24000。支持 8000、16000、22050、24000、32000、44100、48000。如果音频编码格式 codec 为 g711a 或 g711u，音频采样率需设置为 8000。
	SampleRate *int `json:"sample_rate,omitempty"`
	// 输入音频的声道数，支持 1（单声道）、2（双声道）。默认是 1（单声道）。
	Channel *int `json:"channel,omitempty"`
	// 输入音频的位深，默认是 16，支持8、16和24。
	BitDepth *int `json:"bit_depth,omitempty"`
}

// WebSocketOpusConfig configures Opus audio output
type WebSocketOpusConfig struct {
	// 输出 opus 的码率，默认 48000。
	Bitrate *int `json:"bitrate,omitempty"`
	// 输出 opus 是否使用 CBR 编码，默认为 false。
	UseCBR *bool `json:"use_cbr,omitempty"`
	// 输出 opus 的帧长，默认是 10。可选值：2.5、5、10、20、40、60
	FrameSizeMs *float64 `json:"frame_size_ms,omitempty"`
	// 输出音频限流配置，默认不限制。
	LimitConfig *WebSocketAudioLimitConfig `json:"limit_config,omitempty"`
}

// WebSocketPCMConfig configures PCM audio output
type WebSocketPCMConfig struct {
	// 输出 pcm 音频的采样率，默认是 24000。支持 8000、16000、22050、24000、32000、44100、48000。
	SampleRate *int `json:"sample_rate,omitempty"`
	// 输出每个 pcm 包的时长，单位 ms，默认不限制。
	FrameSizeMs *float64 `json:"frame_size_ms,omitempty"`
	// 输出音频限流配置，默认不限制。
	LimitConfig *WebSocketAudioLimitConfig `json:"limit_config,omitempty"`
}

// WebSocketOutputAudio configuration for audio output
type WebSocketOutputAudio struct {
	// Output audio codec, supports pcm, g711a, g711u, opus. Default is pcm.
	Codec *string `json:"codec,omitempty"`
	// 当 codec 设置为 pcm、g711a 或 g711u 时，用于配置 PCM 音频参数。当 codec 设置为 opus 时，不需要设置此字段
	PCMConfig *WebSocketPCMConfig `json:"pcm_config,omitempty"`
	// 当 codec 设置为 pcm 时，不需要设置此字段。
	OpusConfig *WebSocketOpusConfig `json:"opus_config,omitempty"`
	// 输出音频的语速，取值范围 [-50, 100]，默认为 0。-50 表示 0.5 倍速，100 表示 2 倍速。
	SpeechRate *int `json:"speech_rate,omitempty"`
	// 输出音频的音色 ID，默认是柔美女友音色。你可以调用[查看音色列表](https://www.coze.cn/open/docs/developer_guides/list_voices) API 查看当前可用的所有音色 ID。
	VoiceID *string `json:"voice_id,omitempty"`
}

// WebSocketInputTextBufferAppendEvent 流式输入文字
//
// 流式向服务端提交文字的片段。
// docs: https://www.coze.cn/open/docs/developer_guides/tts_event#0ba93be3
// seq:v1/audio/speech:req:2
type WebSocketInputTextBufferAppendEvent struct {
	baseWebSocketEvent
	Data *WebSocketInputTextBufferAppendEventData `json:"data,omitempty"`
}

// WebSocketInputTextBufferAppendEventData contains the text delta
type WebSocketInputTextBufferAppendEventData struct {
	// 需要合成语音的文字片段。
	Delta string `json:"delta"`
}

// WebSocketInputTextBufferCompleteEvent 提交文字
//
// 提交 append 的文本，发送后将收到 input_text_buffer.completed 的下行事件。
// docs: https://www.coze.cn/open/docs/developer_guides/tts_event#ab24ada9
// seq:v1/audio/speech:req:3
type WebSocketInputTextBufferCompleteEvent struct {
	baseWebSocketEvent
}

type WebSocketInputTextBufferCompleteEventData struct{}

// WebSocketSpeechCreatedEvent 语音合成连接成功
//
// 语音合成连接成功后，返回此事件。
// docs: https://www.coze.cn/open/docs/developer_guides/tts_event#23c0993e
// seq:v1/audio/speech:resp:1
type WebSocketSpeechCreatedEvent struct {
	baseWebSocketEvent
}

// WebSocketSpeechUpdatedEvent 配置更新完成
//
// 配置更新成功后，会返回最新的配置。
// docs: https://www.coze.cn/open/docs/developer_guides/tts_event#a3a59fb4
// seq:v1/audio/speech:resp:2
type WebSocketSpeechUpdatedEvent struct {
	baseWebSocketEvent
	Data *WebSocketSpeechUpdatedEventData `json:"data,omitempty"`
}

// WebSocketSpeechUpdatedEventData contains speech session information
type WebSocketSpeechUpdatedEventData struct {
	// 输出音频格式。
	OutputAudio *WebSocketOutputAudio `json:"output_audio,omitempty"`
}

// WebSocketInputTextBufferCompletedEvent input_text_buffer 提交完成
//
// 流式提交的文字完成后，返回此事件。
// docs: https://www.coze.cn/open/docs/developer_guides/tts_event#cf5e0495
type WebSocketInputTextBufferCompletedEvent struct {
	baseWebSocketEvent
}

type WebSocketInputTextBufferCompletedEventData struct{}

// WebSocketSpeechAudioUpdateEvent 合成增量语音
//
// 语音合成产生增量语音时，返回此事件。
// docs: https://www.coze.cn/open/docs/developer_guides/tts_event#98163c71
// seq:v1/audio/speech:resp:4
type WebSocketSpeechAudioUpdateEvent struct {
	baseWebSocketEvent
	Data *WebSocketSpeechAudioUpdateEventData `json:"data,omitempty"`
}

// WebSocketSpeechAudioUpdateEventData contains audio delta
type WebSocketSpeechAudioUpdateEventData struct {
	// 音频片段。(API 返回的是base64编码的音频片段, SDK 已经自动解码为 bytes)
	Delta []byte `json:"delta"`
}

func (r WebSocketSpeechAudioUpdateEvent) dumpWithoutBinary() string {
	b, _ := json.Marshal(map[string]any{
		"type":   r.GetEventType(),
		"id":     r.GetID(),
		"detail": r.GetDetail(),
		"data": map[string]any{
			"delta": fmt.Sprintf("<length: %d>", len(r.Data.Delta)),
		},
	})
	return string(b)
}

// WebSocketSpeechAudioCompletedEvent 合成完成
//
// 语音合成完成后，返回此事件。
// docs: https://www.coze.cn/open/docs/developer_guides/tts_event#f42e9cb7
// seq:v1/audio/speech:resp:5
type WebSocketSpeechAudioCompletedEvent struct {
	baseWebSocketEvent
}

// v1/audio/transcriptions

// req

// WebSocketTranscriptionsUpdateEvent 更新语音识别配置
//
// 更新语音识别配置。若更新成功，会收到 transcriptions.updated 的下行事件，否则，会收到 error 下行事件。
// docs: https://www.coze.cn/open/docs/developer_guides/asr_event#a7ca67ab
// seq:v1/audio/transcriptions:req:1
type WebSocketTranscriptionsUpdateEvent struct {
	baseWebSocketEvent
	Data *WebSocketTranscriptionsUpdateEventData `json:"data,omitempty"`
}

// WebSocketTranscriptionsUpdateEventData contains transcription configuration
type WebSocketTranscriptionsUpdateEventData struct {
	// 输入音频格式。
	InputAudio *WebSocketInputAudio `json:"input_audio,omitempty"`
}

// WebSocketInputAudioBufferAppendEvent 流式上传音频片段
//
// 流式向服务端提交音频的片段。
// docs: https://www.coze.cn/open/docs/developer_guides/asr_event#9ef6e6ca
// seq:v1/audio/transcriptions:req:2
type WebSocketInputAudioBufferAppendEvent struct {
	baseWebSocketEvent
	Data *WebSocketInputAudioBufferAppendEventData `json:"data,omitempty"`
}

// WebSocketInputAudioBufferAppendEventData contains audio delta
type WebSocketInputAudioBufferAppendEventData struct {
	// 音频片段。(API 返回的是base64编码的音频片段, SDK 已经自动解码为 bytes)
	Delta []byte `json:"delta"`
}

// WebSocketInputAudioBufferCompleteEvent 提交音频
//
// 客户端发送 input_audio_buffer.complete 事件来告诉服务端提交音频缓冲区的数据。服务端提交成功后会返回 input_audio_buffer.completed 事件。
// docs: https://www.coze.cn/open/docs/developer_guides/asr_event#f5d76c87
// seq:v1/audio/transcriptions:req:3
type WebSocketInputAudioBufferCompleteEvent struct {
	baseWebSocketEvent
}

type WebSocketInputAudioBufferCompleteEventData struct{}

// WebSocketInputAudioBufferClearEvent 清除缓冲区音频
//
// 客户端发送 input_audio_buffer.clear 事件来告诉服务端清除缓冲区的音频数据。服务端清除完后将返回 input_audio_buffer.cleared 事件。
// docs: https://www.coze.cn/open/docs/developer_guides/asr_event#e98db543
// seq:v1/audio/transcriptions:req:4
type WebSocketInputAudioBufferClearEvent struct {
	baseWebSocketEvent
}

type WebSocketInputAudioBufferClearEventData struct{}

// WebSocketTranscriptionsCreatedEvent 语音识别连接成功
//
// 语音识别连接成功后，返回此事件。
// docs: https://www.coze.cn/open/docs/developer_guides/asr_event#06d772a3
// seq:v1/audio/transcriptions:resp:1
type WebSocketTranscriptionsCreatedEvent struct {
	baseWebSocketEvent
}

// WebSocketTranscriptionsUpdatedEvent 配置更新成功
//
// 配置更新成功后，会返回最新的配置。
// docs: https://www.coze.cn/open/docs/developer_guides/asr_event#3f842df1
// seq:v1/audio/transcriptions:resp:2
type WebSocketTranscriptionsUpdatedEvent struct {
	baseWebSocketEvent
	Data *WebSocketTranscriptionsUpdatedEventData `json:"data,omitempty"`
}

type WebSocketTranscriptionsUpdatedEventData struct {
	// 输入音频格式。
	InputAudio *WebSocketInputAudio `json:"input_audio,omitempty"`
}

// WebSocketInputAudioBufferCompletedEvent 音频提交完成
//
// 客户端发送 input_audio_buffer.complete 事件来告诉服务端提交音频缓冲区的数据。服务端提交成功后会返回 input_audio_buffer.completed 事件。
// docs: https://www.coze.cn/open/docs/developer_guides/asr_event#8d747148
// seq:v1/audio/transcriptions:resp:3
type WebSocketInputAudioBufferCompletedEvent struct {
	baseWebSocketEvent
}

// WebSocketInputAudioBufferClearedEvent 音频清除成功
//
// 客户端发送 input_audio_buffer.clear 事件来告诉服务端清除音频缓冲区的数据。服务端清除完后将返回 input_audio_buffer.cleared 事件。
// docs: https://www.coze.cn/open/docs/developer_guides/asr_event#8211875b
// seq:v1/audio/transcriptions:resp:4
type WebSocketInputAudioBufferClearedEvent struct {
	baseWebSocketEvent
}

// WebSocketTranscriptionsMessageUpdateEvent 识别出文字
//
// 语音识别出文字后，返回此事件，每次都返回全量的识别出来的文字。
// docs: https://www.coze.cn/open/docs/developer_guides/asr_event#772e6d2d
// seq:v1/audio/transcriptions:resp:5
type WebSocketTranscriptionsMessageUpdateEvent struct {
	baseWebSocketEvent
	Data *WebSocketTranscriptionsMessageUpdateEventData `json:"data,omitempty"`
}

type WebSocketTranscriptionsMessageUpdateEventData struct {
	// 识别出的文字。
	Content string `json:"content"`
}

// WebSocketTranscriptionsMessageCompletedEvent 识别完成
//
// 语音识别完成后，返回此事件。
// docs: https://www.coze.cn/open/docs/developer_guides/asr_event#0c36158c
type WebSocketTranscriptionsMessageCompletedEvent struct {
	baseWebSocketEvent
}

type IWebSocketAudioSpeechHandler interface {
	OnClientError(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketClientErrorEvent) error
	OnClosed(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketClosedEvent) error
	OnError(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketErrorEvent) error
	OnSpeechCreated(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketSpeechCreatedEvent) error
	OnSpeechUpdated(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketSpeechUpdatedEvent) error
	OnInputTextBufferCompleted(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketInputTextBufferCompletedEvent) error
	OnSpeechAudioUpdate(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketSpeechAudioUpdateEvent) error
	OnSpeechAudioCompleted(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketSpeechAudioCompletedEvent) error
}

type BaseWebSocketAudioSpeechHandler struct{}

func (BaseWebSocketAudioSpeechHandler) OnClientError(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketClientErrorEvent) error {
	return nil
}

func (BaseWebSocketAudioSpeechHandler) OnClosed(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketClosedEvent) error {
	return nil
}

func (BaseWebSocketAudioSpeechHandler) OnError(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketErrorEvent) error {
	return nil
}

func (BaseWebSocketAudioSpeechHandler) OnSpeechCreated(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketSpeechCreatedEvent) error {
	return nil
}

func (BaseWebSocketAudioSpeechHandler) OnSpeechUpdated(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketSpeechUpdatedEvent) error {
	return nil
}

func (BaseWebSocketAudioSpeechHandler) OnInputTextBufferCompleted(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketInputTextBufferCompletedEvent) error {
	return nil
}

func (BaseWebSocketAudioSpeechHandler) OnSpeechAudioUpdate(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketSpeechAudioUpdateEvent) error {
	return nil
}

func (BaseWebSocketAudioSpeechHandler) OnSpeechAudioCompleted(ctx context.Context, cli *WebSocketAudioSpeech, event *WebSocketSpeechAudioCompletedEvent) error {
	return nil
}

type IWebSocketAudioTranscriptionHandler interface {
	OnClientError(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketClientErrorEvent) error
	OnClosed(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketClosedEvent) error
	OnError(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketErrorEvent) error
	OnTranscriptionsCreated(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketTranscriptionsCreatedEvent) error
	OnTranscriptionsUpdated(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketTranscriptionsUpdatedEvent) error
	OnInputAudioBufferCompleted(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketInputAudioBufferCompletedEvent) error
	OnInputAudioBufferCleared(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketInputAudioBufferClearedEvent) error
	OnTranscriptionsMessageUpdate(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketTranscriptionsMessageUpdateEvent) error
	OnTranscriptionsMessageCompleted(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketTranscriptionsMessageCompletedEvent) error
}

type BaseWebSocketAudioTranscriptionHandler struct{}

func (BaseWebSocketAudioTranscriptionHandler) OnClientError(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketClientErrorEvent) error {
	return nil
}

func (BaseWebSocketAudioTranscriptionHandler) OnClosed(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketClosedEvent) error {
	return nil
}

func (BaseWebSocketAudioTranscriptionHandler) OnError(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketErrorEvent) error {
	return nil
}

func (BaseWebSocketAudioTranscriptionHandler) OnTranscriptionsCreated(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketTranscriptionsCreatedEvent) error {
	return nil
}

func (BaseWebSocketAudioTranscriptionHandler) OnTranscriptionsUpdated(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketTranscriptionsUpdatedEvent) error {
	return nil
}

func (BaseWebSocketAudioTranscriptionHandler) OnInputAudioBufferCompleted(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketInputAudioBufferCompletedEvent) error {
	return nil
}

func (BaseWebSocketAudioTranscriptionHandler) OnInputAudioBufferCleared(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketInputAudioBufferClearedEvent) error {
	return nil
}

func (BaseWebSocketAudioTranscriptionHandler) OnTranscriptionsMessageUpdate(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketTranscriptionsMessageUpdateEvent) error {
	return nil
}

func (BaseWebSocketAudioTranscriptionHandler) OnTranscriptionsMessageCompleted(ctx context.Context, cli *WebSocketAudioTranscription, event *WebSocketTranscriptionsMessageCompletedEvent) error {
	return nil
}

func newWebSocketEvent(eventType WebSocketEventType, data any) IWebSocketEvent {
	eventStructType, exists := websocketEvents[string(eventType)]
	if !exists {
		return nil
	}
	eventValue := reflect.New(eventStructType).Elem()

	eventTypeField := eventValue.FieldByName("EventType")
	if eventTypeField.IsValid() && eventTypeField.CanSet() {
		eventTypeField.SetString(string(eventType))
	}
	dataField := eventValue.FieldByName("Data")
	if dataField.IsValid() && dataField.CanSet() {
		dataField.Set(reflect.ValueOf(data))
	}
	return eventValue.Interface().(IWebSocketEvent)
}
