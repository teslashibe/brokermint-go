// Package brokermint is a small, dependency-free Go client + MCP tool surface
// for the Brokermint REST API (https://my.brokermint.com/api).
//
// # Authentication
//
// Brokermint authenticates with an API key passed as the api_key query
// parameter on every request. Generate a key from Settings → API in the
// Brokermint web app. See https://brokermint.com/api/.
//
// Note on versions: transactions live under /v2 while most other resources
// (contacts, commissions, checklists, users) live under /v1. This client
// handles the version prefix per method.
package brokermint

import (
	"net/http"
	"strings"
	"time"
)

const (
	baseURL          = "https://my.brokermint.com/api"
	defaultUserAgent = "brokermint-go/0.1 (+https://github.com/teslashibe/brokermint-go)"
	defaultTimeout   = 30 * time.Second
	defaultRetries   = 3
	defaultRetryBase = 500 * time.Millisecond
)

// Client talks to the Brokermint API.
type Client struct {
	apiKey     string
	httpClient *http.Client
	userAgent  string
	maxRetries int
	retryBase  time.Duration
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient overrides the default *http.Client. Nil is ignored.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithUserAgent overrides the default User-Agent.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if ua != "" {
			c.userAgent = ua
		}
	}
}

// WithRetry sets the retry policy for 429 / 5xx responses.
func WithRetry(maxRetries int, base time.Duration) Option {
	return func(c *Client) {
		c.maxRetries = maxRetries
		c.retryBase = base
	}
}

// New constructs a Client. The API key is required.
func New(apiKey string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, ErrInvalidAuth
	}
	c := &Client{
		apiKey:     strings.TrimSpace(apiKey),
		httpClient: &http.Client{Timeout: defaultTimeout},
		userAgent:  defaultUserAgent,
		maxRetries: defaultRetries,
		retryBase:  defaultRetryBase,
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}
