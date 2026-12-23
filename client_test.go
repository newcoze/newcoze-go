package newcoze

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

func TestNewAPI(t *testing.T) {
	as := assert.New(t)
	t.Run("base url is required", func(t *testing.T) {
		auth := &mockAuth{token: "ncz_test_token"}
		api := NewAPI(auth, "")

		as.Equal("", api.baseURL)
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

		api := NewAPI(auth, customURL,
			WithHttpClient(customClient),
			WithLogLevel(LogLevelDebug),
			WithLogger(customLogger),
			WithEnableLogID(true),
		)

		as.Equal(customURL, api.baseURL)
		as.NotNil(api.Workflows)
		as.NotNil(api.Datasets)
	})

	t.Run("trailing slash is trimmed", func(t *testing.T) {
		auth := &mockAuth{token: "ncz_test_token"}
		api := NewAPI(auth, "https://custom.newcoze.local/")
		as.Equal("https://custom.newcoze.local", api.baseURL)
	})
}

type mockLogger struct{}

func (m *mockLogger) Log(ctx context.Context, level LogLevel, message string, args ...interface{}) {
}

func (m *mockLogger) Errorf(format string, args ...interface{}) {}
