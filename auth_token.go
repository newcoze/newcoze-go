package newcoze

import "context"

type Auth interface {
	Token(ctx context.Context) (string, error)
}

var _ Auth = &tokenAuthImpl{}

// tokenAuthImpl implements the Auth interface with a fixed space API key.
type tokenAuthImpl struct {
	accessToken string
}

// NewTokenAuth creates a new token authentication instance.
func NewTokenAuth(accessToken string) Auth {
	return &tokenAuthImpl{
		accessToken: accessToken,
	}
}

// Token returns the access token.
func (r *tokenAuthImpl) Token(ctx context.Context) (string, error) {
	return r.accessToken, nil
}
