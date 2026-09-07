// Package apiproxy — Gopher Workplace challenge.
package apiproxy

import (
	"context"
	"errors"
	"fmt"
)

// CallBackend forwards the proxied request to the backend service.
type CallBackend func(ctx context.Context) (string, error)

// Failure classes the proxy reports upstream. They are not cosmetic: the retry
// budget and the error budget are driven off them, and only ErrBackendTimeout
// counts against the backend's reliability target.
var (
	ErrClientGone     = errors.New("client went away")
	ErrBackendTimeout = errors.New("backend timed out")
	ErrBackendFailed  = errors.New("backend failed")
)

// Proxy forwards one request and classifies whatever comes back, wrapping the
// original error so the details survive.
//
// Examples:
//
//	Proxy(ctx, backend that answers)             => the body, nil
//	Proxy(ctx, backend that blows its deadline)  => "", ErrBackendTimeout
//	Proxy(cancelled ctx, backend)                => "", ErrClientGone
func Proxy(ctx context.Context, call CallBackend) (string, error) {
	body, err := call(ctx)
	if err == nil {
		return body, nil
	}
	// CHANGE CODE BELOW THIS LINE
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return "", fmt.Errorf("%w: %w", ErrClientGone, err)
	}
	// CHANGE CODE ABOVE THIS LINE
	return "", fmt.Errorf("%w: %w", ErrBackendFailed, err)
}
