package newcoze

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenAuth(t *testing.T) {
	auth := NewTokenAuth("ncz_test_space_key")
	token, err := auth.Token(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "ncz_test_space_key", token)
}
