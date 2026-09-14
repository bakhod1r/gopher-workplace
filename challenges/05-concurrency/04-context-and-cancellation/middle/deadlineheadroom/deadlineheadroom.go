// Package deadlineheadroom — Gopher Workplace challenge.
package deadlineheadroom

import (
	"context"
	"errors"
	"time"
)

// CallDownstream issues the outbound RPC to the next service in the chain.
type CallDownstream func(ctx context.Context) (string, error)

// ErrInsufficientDeadline reports that the inbound deadline leaves less time
// than the headroom this service needs to serialise and return its own answer,
// so the downstream call is refused instead of started.
var ErrInsufficientDeadline = errors.New("not enough time left for the downstream call")

// CallWithHeadroom forwards a request to the next service in the chain while
// keeping a slice of the inbound deadline for itself. A service that hands its
// entire remaining budget to the downstream call has none left to serialise the
// response, so the caller times out on a reply that was already computed —
// wasted work at every hop.
//
// A request with no inbound deadline is forwarded unchanged: there is no budget
// to divide. A request whose remaining time is already inside the headroom
// fails fast with ErrInsufficientDeadline and never touches the network.
//
// Examples:
//
//	CallWithHeadroom(ctx with 1s left, 100ms, call) => the reply (call gets ~900ms)
//	CallWithHeadroom(ctx with no deadline, 100ms, call) => the reply (no deadline added)
//	CallWithHeadroom(ctx with 50ms left, 100ms, call)   => "", ErrInsufficientDeadline
func CallWithHeadroom(ctx context.Context, headroom time.Duration, call CallDownstream) (string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
