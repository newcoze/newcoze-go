package newcoze

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewError(t *testing.T) {
	as := assert.New(t)

	t.Run("new", func(t *testing.T) {
		err := NewError(1001, "test error", "test-log-id")
		as.NotNil(err)
		as.Equal(1001, err.Code)
		as.Equal("test error", err.Message)
		as.Equal("test-log-id", err.LogID)
	})

	t.Run("Error()", func(t *testing.T) {
		err := NewError(1001, "test error", "test-log-id")
		expectedMsg := "code=1001, message=test error, logid=test-log-id"
		as.Equal(expectedMsg, err.Error())
	})
}

func TestAsError(t *testing.T) {
	as := assert.New(t)
	tests := []struct {
		name     string
		err      error
		wantErr  *Error
		wantBool bool
	}{
		{
			name:     "nil error",
			err:      nil,
			wantErr:  nil,
			wantBool: false,
		},
		{
			name:     "non-Error",
			err:      errors.New("standard error"),
			wantErr:  nil,
			wantBool: false,
		},
		{
			name:     "Error",
			err:      NewError(1001, "test error", "test-log-id"),
			wantErr:  NewError(1001, "test error", "test-log-id"),
			wantBool: true,
		},
		{
			name: "wrapped Error",
			err: fmt.Errorf("wrapped: %w",
				NewError(1001, "test error", "test-log-id")),
			wantErr:  NewError(1001, "test error", "test-log-id"),
			wantBool: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotErr, gotBool := AsError(tt.err)
			as.Equal(tt.wantBool, gotBool)
			if tt.wantErr != nil {
				as.Equal(tt.wantErr.Code, gotErr.Code)
				as.Equal(tt.wantErr.Message, gotErr.Message)
				as.Equal(tt.wantErr.LogID, gotErr.LogID)
			} else {
				as.Nil(gotErr)
			}
		})
	}
}
