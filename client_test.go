package coze

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

type mockAuth struct {
	token string
	err   error
}

func (m *mockAuth) Token(ctx context.Context) (string, error) {
	return m.token, m.err
}

func TestNewCozeAPI(t *testing.T) {
	as := assert.New(t)
	t.Run("default initialization", func(t *testing.T) {
		auth := &mockAuth{token: "ncz_test_token"}
		api := NewCozeAPI(auth)

		as.Equal(ComBaseURL, api.baseURL)
		as.NotNil(api.Workflows)
		as.NotNil(api.Workflows.Runs)
		as.NotNil(api.Workflows.Runs.Histories)
		as.NotNil(api.Workflows.Chat)
		as.NotNil(api.Datasets)
	})

	t.Run("custom options", func(t *testing.T) {
		auth := &mockAuth{token: "ncz_test_token"}
		customURL := "https://custom.newcoze.local"
		customClient := &http.Client{Timeout: 30}
		customLogger := &mockLogger{}

		api := NewCozeAPI(auth,
			WithBaseURL(customURL),
			WithHttpClient(customClient),
			WithLogLevel(LogLevelDebug),
			WithLogger(customLogger),
			WithEnableLogID(true),
		)

		as.Equal(customURL, api.baseURL)
		as.NotNil(api.Workflows)
		as.NotNil(api.Datasets)
	})
}

type mockLogger struct{}

func (m *mockLogger) Log(ctx context.Context, level LogLevel, message string, args ...interface{}) {
}

func (m *mockLogger) Errorf(format string, args ...interface{}) {}
