package brokermint

import (
	"errors"
	"fmt"
)

// Sentinel errors.
var (
	ErrInvalidAuth   = errors.New("brokermint: missing or invalid API key")
	ErrUnauthorized  = errors.New("brokermint: unauthorized (bad API key)")
	ErrForbidden     = errors.New("brokermint: forbidden")
	ErrNotFound      = errors.New("brokermint: not found")
	ErrRateLimited   = errors.New("brokermint: rate limited")
	ErrInvalidParams = errors.New("brokermint: invalid parameters")
	ErrRequestFailed = errors.New("brokermint: request failed")
)

// HTTPError is returned for unexpected non-2xx responses.
type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("brokermint: HTTP %d: %s", e.StatusCode, e.Body)
}
