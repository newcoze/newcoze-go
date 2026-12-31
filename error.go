package newcoze

import (
	"errors"
	"fmt"
)

const (
	// CodeInvalidParameter is used for client-side parameter validation failures.
	CodeInvalidParameter = 400
)

type Error struct {
	Code    int
	Message string
	LogID   string
}

func NewError(code int, msg, logID string) *Error {
	return &Error{
		Code:    code,
		Message: msg,
		LogID:   logID,
	}
}

// Error implements the error interface
func (e *Error) Error() string {
	return fmt.Sprintf("code=%d, message=%s, logid=%s",
		e.Code,
		e.Message,
		e.LogID)
}

// AsError checks if the error is of type Error
func AsError(err error) (*Error, bool) {
	var newapiErr *Error
	if errors.As(err, &newapiErr) {
		return newapiErr, true
	}
	return nil, false
}
