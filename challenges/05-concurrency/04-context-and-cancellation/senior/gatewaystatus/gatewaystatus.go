// Package gatewaystatus — Gopher Workplace challenge.
package gatewaystatus

import (
	"context"
	"errors"
)

// Statuses the API gateway reports for one upstream call.
const (
	StatusOK             = 200
	StatusInternalError  = 500
	StatusGatewayTimeout = 504
	StatusClientClosed   = 499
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
	// CHANGE CODE BELOW THIS LINE
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return StatusClientClosed
	}
	// CHANGE CODE ABOVE THIS LINE
	return StatusInternalError
}
