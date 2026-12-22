package coze

import (
	"net/http"
	"time"
)

type CozeAPI struct {
	Workflows *workflows
	Datasets  *datasets
	baseURL   string
}

type clientOption struct {
	baseURL     string
	client      HTTPClient
	logLevel    LogLevel
	logger      Logger
	auth        Auth
	enableLogID bool
	headers     http.Header
}

type CozeAPIOption func(*clientOption)

// WithBaseURL sets the base URL for the API.
func WithBaseURL(baseURL string) CozeAPIOption {
	return func(opt *clientOption) {
		opt.baseURL = baseURL
	}
}

// WithHttpClient sets a custom HTTP client.
func WithHttpClient(client HTTPClient) CozeAPIOption {
	return func(opt *clientOption) {
		opt.client = client
	}
}

// WithLogLevel sets the logging level.
func WithLogLevel(level LogLevel) CozeAPIOption {
	return func(opt *clientOption) {
		opt.logLevel = level
	}
}

func WithLogger(logger Logger) CozeAPIOption {
	return func(opt *clientOption) {
		opt.logger = logger
		setLogger(logger)
	}
}

func WithEnableLogID(enableLogID bool) CozeAPIOption {
	return func(opt *clientOption) {
		opt.enableLogID = enableLogID
	}
}

func WithHeaders(headers http.Header) CozeAPIOption {
	return func(opt *clientOption) {
		opt.headers = headers
	}
}

func NewCozeAPI(auth Auth, opts ...CozeAPIOption) CozeAPI {
	opt := &clientOption{
		baseURL:  ComBaseURL,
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

	return CozeAPI{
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
