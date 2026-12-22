package rpc

import (
	"errors"
	"strings"

	"connectrpc.com/connect/v2/connecthttp"
)

var (
	// ErrInvalidOrigin is returned when AllowedOrigins contains a wildcard or "null" origin.
	ErrInvalidOrigin = errors.New("rpc: allowed origin must be an explicit origin without wildcards or null")
)

// Config defines explicit ConnectRPC v2 HTTP/WebSocket mounting options.
type Config struct {
	// EnableWebSocket opts into ConnectRPC v2 browser bidirectional/client streaming over WebSocket.
	EnableWebSocket bool
	// AllowedOrigins lists explicit cross-origin web origins permitted to upgrade to WebSocket.
	// When empty, ConnectRPC enforces same-origin checks by default.
	AllowedOrigins []string
	// AllowedHeaders lists explicit request headers clients may send in the first WebSocket message.
	AllowedHeaders []string
}

// Validate checks WebSocket security invariants so origin checks are never silently weakened.
func (c Config) Validate() error {
	for _, origin := range c.AllowedOrigins {
		trimmed := strings.TrimSpace(origin)
		if trimmed == "" || strings.Contains(trimmed, "*") || strings.EqualFold(trimmed, "null") {
			return ErrInvalidOrigin
		}
	}
	return nil
}

// MountOptions converts Config into validated ConnectRPC v2 connecthttp options.
func (c Config) MountOptions() ([]connecthttp.Option, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if !c.EnableWebSocket {
		return nil, nil
	}

	opts := []connecthttp.Option{connecthttp.WithWebSocket()}
	if len(c.AllowedOrigins) > 0 {
		origins := make([]string, 0, len(c.AllowedOrigins))
		for _, o := range c.AllowedOrigins {
			origins = append(origins, strings.TrimSpace(o))
		}
		opts = append(opts, connecthttp.WithWebSocketAllowedOrigins(origins...))
	}
	if len(c.AllowedHeaders) > 0 {
		headers := make([]string, 0, len(c.AllowedHeaders))
		for _, h := range c.AllowedHeaders {
			if trimmed := strings.TrimSpace(h); trimmed != "" {
				headers = append(headers, trimmed)
			}
		}
		if len(headers) > 0 {
			opts = append(opts, connecthttp.WithWebSocketAllowedHeaders(headers...))
		}
	}
	return opts, nil
}
