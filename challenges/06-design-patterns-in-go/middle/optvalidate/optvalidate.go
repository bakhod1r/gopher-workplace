// Package optvalidate — Gopher Workplace challenge.
package optvalidate

import (
	"errors"
	"time"
)

// Sentinel errors reported by the options.
var (
	ErrEmptyBaseURL = errors.New("optvalidate: base URL is empty")
	ErrBadTimeout   = errors.New("optvalidate: timeout must be positive")
	ErrBadRetries   = errors.New("optvalidate: retries must not be negative")
)

// Client is the configured result of New.
type Client struct {
	BaseURL string
	Timeout time.Duration
	Retries int
}

// Option customises a Client during construction and may reject its input.
type Option func(*Client) error

// WithBaseURL sets the base URL. An empty url is rejected with ErrEmptyBaseURL.
func WithBaseURL(url string) Option {
	// TODO(candidate): validate, then set BaseURL.
	panic("not implemented")
}

// WithTimeout sets the request timeout. A non-positive d is rejected with
// ErrBadTimeout.
func WithTimeout(d time.Duration) Option {
	// TODO(candidate): validate, then set Timeout.
	panic("not implemented")
}

// WithRetries sets the retry budget. A negative n is rejected with ErrBadRetries.
func WithRetries(n int) Option {
	// TODO(candidate): validate, then set Retries.
	panic("not implemented")
}

// New builds a Client from the defaults, then applies every option in order.
//
// The first option that fails aborts construction: New returns a nil Client and
// that option's error, and no later option runs. A rejected option must leave
// nothing behind — a failed New has no partially configured result to hand out.
//
// Defaults: BaseURL "http://localhost", Timeout 5s, Retries 3.
//
// Examples:
//
//	New()                          => &Client{"http://localhost", 5s, 3}, nil
//	New(WithRetries(0))            => &Client{"http://localhost", 5s, 0}, nil
//	New(WithTimeout(0))            => nil, ErrBadTimeout
func New(opts ...Option) (*Client, error) {
	// TODO(candidate): apply opts in order, stopping at the first error.
	panic("not implemented")
}
