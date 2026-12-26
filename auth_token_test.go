package newcoze

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenAuth(t *testing.T) {
	auth := NewTokenAuth("sk-test_space_key")
	token, err := auth.Token(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "sk-test_space_key", token)
}
