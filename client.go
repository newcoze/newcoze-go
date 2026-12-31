package newcoze

import (
	"net/http"
	"strings"
	"time"
)

type API struct {
	Workflows *workflows
	Datasets  *datasets
	baseURL   string
}

type clientOption struct {
	baseURL      string
	client       HTTPClient
	logLevel     LogLevel
	logger       Logger
	auth         Auth
	enableLogID  bool
	headers      http.Header
	raiseOnError *bool
}

type Option func(*clientOption)

// WithHttpClient sets a custom HTTP client.
func WithHttpClient(client HTTPClient) Option {
	return func(opt *clientOption) {
		opt.client = client
	}
}

// WithLogLevel sets the logging level.
func WithLogLevel(level LogLevel) Option {
	return func(opt *clientOption) {
		opt.logLevel = level
	}
}

func WithLogger(logger Logger) Option {
	return func(opt *clientOption) {
		opt.logger = logger
		setLogger(logger)
	}
}

func WithEnableLogID(enableLogID bool) Option {
	return func(opt *clientOption) {
		opt.enableLogID = enableLogID
	}
}

func WithHeaders(headers http.Header) Option {
	return func(opt *clientOption) {
		opt.headers = headers
	}
}

// WithRaiseOnError controls whether streaming methods return/emit an error on SSE Error events.
// It defaults to true; pass false (either to NewAPI or to a stream method call) to receive Error
// events as regular stream items instead.
func WithRaiseOnError(raiseOnError bool) Option {
	return func(opt *clientOption) {
		opt.raiseOnError = &raiseOnError
	}
}

// NewAPI creates a client for the Newcoze OpenAPI.
//
// baseURL is required: the SDK does not embed any endpoint, so the caller has to
// point the client at its own Newcoze deployment (for example "https://your-newcoze-host").
func NewAPI(auth Auth, baseURL string, opts ...Option) API {
	opt := &clientOption{
		baseURL:  strings.TrimRight(baseURL, "/"),
		client:   nil,
		logLevel: LogLevelInfo,
		auth:     auth,
	}
	for _, option := range opts {
		option(opt)
	}
	if opt.client == nil {
		opt.client = &http.Client{
			Timeout: time.Second * 60,
		}
	}

	c := newCore(opt)
	setLevel(opt.logLevel)

	return API{
		Workflows: newWorkflows(c),
		Datasets:  newDatasets(c),
		baseURL:   opt.baseURL,
	}
}

type core struct {
	*clientOption
}

func newCore(opt *clientOption) *core {
	if opt.client == nil {
		opt.client = &http.Client{
			Timeout: time.Second * 60,
		}
	}
	return &core{
		clientOption: opt,
	}
}
