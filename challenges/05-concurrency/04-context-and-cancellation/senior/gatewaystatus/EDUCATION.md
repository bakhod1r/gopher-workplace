# Timeout Is Not the Same as Hang-Up

## Intuition

`context.Canceled` and `context.DeadlineExceeded` are both "the context is over", but operationally they are opposites. Folding them into one branch is comfortable to write and destroys the only signal that tells the on-call whether to get up.

## Approach

1. Return `StatusOK` for a nil error.
2. Test `context.DeadlineExceeded` with `errors.Is` first and return `StatusGatewayTimeout`.
3. Test `context.Canceled` next and return `StatusClientClosed`.
4. Fall through to `StatusInternalError` for anything else.

## Solution

```go
// Package gatewaystatus — Gopher Workplace challenge.
package gatewaystatus

import (
	"context"
	"errors"
)

// Statuses the API gateway reports for one upstream call.
const (
	StatusOK            = 200
	StatusInternalError = 500
	StatusGatewayTimeout = 504
	StatusClientClosed  = 499
)

// Upstream calls the backing service for this route.
type Upstream func(ctx context.Context) error

// GatewayStatus calls the upstream service and maps the outcome onto the status
// the gateway records. The two context failures mean opposite things to whoever
// reads the dashboard: a deadline is *our* backend being too slow (504, pages
// the on-call), a cancellation is the client walking away (499, nobody's fault).
//
// Examples:
//
//	GatewayStatus(ctx, upstream that succeeds)         => 200
//	GatewayStatus(ctx, upstream that times out)        => 504
//	GatewayStatus(ctx, upstream cancelled by client)   => 499
func GatewayStatus(ctx context.Context, call Upstream) int {
	err := call(ctx)
	if err == nil {
		return StatusOK
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return StatusGatewayTimeout
	}
	if errors.Is(err, context.Canceled) {
		return StatusClientClosed
	}
	return StatusInternalError
}
```

## Walkthrough

- `upstream_deadline_exceeded` runs against a context whose deadline is in 1970, so the upstream returns `context.DeadlineExceeded`.
- The defective branch matches on either sentinel and returns 499 — the timeout is filed as a client hang-up.
- Split into two branches, the deadline matches first and the call is recorded as 504.
- `wrapped_deadline` proves the check goes through `%w`: `errors.Is` unwraps, `==` would not.

## Pitfalls

- The defect: one branch maps both sentinels to `StatusClientClosed`, reporting every timeout as a hang-up. Fix: match `DeadlineExceeded` separately and return `StatusGatewayTimeout`.
- Comparing with `err == context.DeadlineExceeded` — a wrapped error then falls through to 500.
- Mapping every context error to 500, which pages the on-call for clients closing tabs.
- Reading `ctx.Err()` instead of the returned error, which loses whatever the upstream actually reported.
