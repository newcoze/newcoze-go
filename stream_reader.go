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

type streamable interface {
	ChatEvent | WorkflowEvent | NopEvent
}

type NopEvent struct{}

type Stream[T streamable] interface {
	Responser
	Close() error
	Recv() (*T, error)
}

type eventProcessor[T streamable] func(ctx context.Context, core *core, line []byte, reader *bufio.Reader) (*T, bool, error)

type streamReader[T streamable] struct {
	// un-mutable
	ctx          context.Context
	core         *core
	response     *http.Response
	httpResponse *httpResponse
	processor    eventProcessor[T]
	raiseOnError bool

	isFinished bool
	reader     *bufio.Reader
}

func newStream[T streamable](ctx context.Context, core *core, resp *http.Response, processor eventProcessor[T], opts ...Option) Stream[T] {
	if resp == nil {
		return nil
	}
	raiseOnError := true
	if core != nil && core.clientOption != nil && core.raiseOnError != nil {
		raiseOnError = *core.raiseOnError
	}
	if len(opts) > 0 {
		callOpt := &clientOption{}
		for _, opt := range opts {
			if opt != nil {
				opt(callOpt)
			}
		}
		if callOpt.raiseOnError != nil {
			raiseOnError = *callOpt.raiseOnError
		}
	}
	return &streamReader[T]{
		ctx:          ctx,
		core:         core,
		response:     resp,
		httpResponse: newHTTPResponse(resp),
		processor:    processor,
		raiseOnError: raiseOnError,
		reader:       bufio.NewReader(resp.Body),
	}
}

func (s *streamReader[T]) Recv() (response *T, err error) {
	return s.processLines()
}

func (s *streamReader[T]) processLines() (*T, error) {
	if s.isFinished {
		return nil, io.EOF
	}
	if err := s.checkRespErr(); err != nil {
		s.isFinished = true
		return nil, err
	}
	for {
		lineStr, readErr := readSSELine(s.reader)
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				s.isFinished = true
			}
			return nil, readErr
		}
		if lineStr == "" {
			continue
		}
		event, isDone, err := s.processor(s.ctx, s.core, []byte(lineStr), s.reader)
		if err != nil {
			return nil, err
		}
		if event == nil {
			continue
		}
		if s.raiseOnError {
			if streamErr := streamEventError(any(event), s.httpResponse.LogID()); streamErr != nil {
				s.isFinished = true
				return nil, streamErr
			}
		}
		s.isFinished = isDone && !isStreamErrorEvent(any(event))
		return event, nil
	}
}

func readSSEBlock(firstLine []byte, reader *bufio.Reader) (map[string]string, error) {
	fields := map[string]string{}
	var dataParts []string

	processField := func(line string) {
		if strings.HasPrefix(line, ":") {
			return
		}
		switch {
		case strings.HasPrefix(line, "id:"):
			fields["id"] = strings.TrimSpace(strings.TrimPrefix(line, "id:"))
		case strings.HasPrefix(line, "event:"):
			fields["event"] = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		case strings.HasPrefix(line, "data:"):
			dataParts = append(dataParts, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}

	line := strings.TrimRight(string(firstLine), "\r\n")
	if line != "" {
		processField(line)
	}

	for {
		nextLine, err := readSSELine(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		if nextLine == "" {
			break
		}
		processField(nextLine)
	}

	if len(dataParts) > 0 {
		fields["data"] = strings.Join(dataParts, "\n")
	}
	return fields, nil
}

func readSSELine(reader *bufio.Reader) (string, error) {
	s, err := reader.ReadString('\n')
	if err != nil {
		if errors.Is(err, io.EOF) && len(s) > 0 {
			return strings.TrimRight(s, "\r\n"), nil
		}
		return "", err
	}
	return strings.TrimRight(s, "\r\n"), nil
}

func isStreamErrorEvent(event any) bool {
	switch ev := event.(type) {
	case *WorkflowEvent:
		return ev != nil && ev.Event == WorkflowEventTypeError
	case *ChatEvent:
		return ev != nil && ev.Event == ChatEventError
	default:
		return false
	}
}

func streamEventError(event any, logID string) error {
	switch ev := event.(type) {
	case *WorkflowEvent:
		if ev == nil || ev.Event != WorkflowEventTypeError {
			return nil
		}
		code := 0
		msg := "workflow stream failed with Error event"
		if ev.Error != nil {
			code = ev.Error.ErrorCode
			if ev.Error.ErrorMessage != "" {
				msg = ev.Error.ErrorMessage
			}
			if logID == "" {
				logID = ev.Error.LogID
			}
		}
		if code == 0 {
			code = -1
		}
		return NewError(code, msg, logID)
	case *ChatEvent:
		if ev == nil || ev.Event != ChatEventError {
			return nil
		}
		code := 0
		msg := "chat stream failed with error event"
		if ev.Error != nil {
			code = ev.Error.Code
			if ev.Error.Msg != "" {
				msg = ev.Error.Msg
			}
			if logID == "" {
				logID = ev.Error.LogID
			}
		}
		if code == 0 {
			code = -1
		}
		return NewError(code, msg, logID)
	default:
		return nil
	}
}

func (s *streamReader[T]) checkRespErr() error {
	contentType := s.response.Header.Get("Content-Type")
	if contentType != "" && strings.Contains(contentType, "application/json") {
		respStr, err := io.ReadAll(s.response.Body)
		if err != nil {
			logger.Warnf(s.ctx, "Error reading response body: %v", err)
			return err
		}
		baseResp := &baseResponse{}
		_ = json.Unmarshal(respStr, baseResp)
		if baseResp.Code != 0 {
			logID := s.httpResponse.LogID()
			if logID == "" {
				_, _, logID = parseErrorEnvelope(string(respStr))
			}
			logger.Warnf(s.ctx, "request failed, body=%s, log_id=%s", string(respStr), logID)
			return NewError(baseResp.Code, baseResp.Msg, logID)
		}
		if s.response.StatusCode < http.StatusOK || s.response.StatusCode >= http.StatusMultipleChoices {
			code, msg, detailLogID := parseErrorEnvelope(string(respStr))
			if code == 0 {
				code = s.response.StatusCode
			}
			if msg == "" {
				msg = http.StatusText(s.response.StatusCode)
			}
			logID := s.httpResponse.LogID()
			if logID == "" {
				logID = detailLogID
			}
			return NewError(code, msg, logID)
		}
		return nil
	}
	return nil
}

func (s *streamReader[T]) Close() error {
	return s.response.Body.Close()
}

func (s *streamReader[T]) Response() HTTPResponse {
	return s.httpResponse
}
