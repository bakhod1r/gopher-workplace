# Two Context Errors, One Bucket

## Intuition

`context.Canceled` and `context.DeadlineExceeded` are both "the context is over", and that similarity is a trap: one is the client's decision, the other is your backend missing its deadline. Merging them into one branch is one keystroke and permanently blinds every metric built on the classification.

## Approach

1. Return early on a nil error.
2. Match `context.DeadlineExceeded` with `errors.Is` first and wrap it as `ErrBackendTimeout`.
3. Match `context.Canceled` next and wrap it as `ErrClientGone`.
4. Everything else becomes `ErrBackendFailed`, wrapping the original either way.

## Solution

```go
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
	if errors.Is(err, context.DeadlineExceeded) {
		return "", fmt.Errorf("%w: %w", ErrBackendTimeout, err)
	}
	if errors.Is(err, context.Canceled) {
		return "", fmt.Errorf("%w: %w", ErrClientGone, err)
	}
	return "", fmt.Errorf("%w: %w", ErrBackendFailed, err)
}
```

## Walkthrough

- `backend_blew_its_deadline` runs against a context whose deadline is long past, so the client returns `context.DeadlineExceeded`.
- The defect's combined branch classifies it as `ErrClientGone`, and the test's exclusivity check fires: the error must not be in two classes, and it is in the wrong one.
- Split into two branches, it comes back as `ErrBackendTimeout` still wrapping `context.DeadlineExceeded`.
- `wrapped_deadline` shows why `errors.Is` is required: the client's annotation would defeat an `==` comparison and drop the call into `ErrBackendFailed`.

## Pitfalls

- The defect: one branch classifies both context sentinels as `ErrClientGone`. Fix: classify `DeadlineExceeded` separately as `ErrBackendTimeout`.
- Using `==` instead of `errors.Is`, which misses every wrapped context error.
- Wrapping the class without the cause (or the other way round), so one of the two is unreachable.
- Classifying from `ctx.Err()` rather than the returned error: the backend's own deadline may have expired while the caller's is fine.
