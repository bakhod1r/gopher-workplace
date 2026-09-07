// Package apifallback — Gopher Workplace challenge.
package apifallback

import (
	"context"
	"time"
)

// Verify asks one address-verification vendor to normalise an address.
type Verify func(ctx context.Context) (string, error)

// VerifyWithFallback checks an address against the cheap primary vendor and
// falls back to the expensive one when the primary cannot answer. The primary
// gets only a slice of the request budget: if it were given the whole budget a
// slow vendor would leave no time for the fallback, which is the failure mode
// this whole arrangement exists to prevent.
//
// The fallback runs on the caller's context, so it inherits whatever is left of
// the request budget. A request that ended while the primary was working is
// over for good — the fallback is not attempted.
//
// Examples:
//
//	VerifyWithFallback(ctx, primary that answers, secondary, time.Second) => the primary's answer
//	VerifyWithFallback(ctx, primary that fails, secondary, time.Second)   => the secondary's answer
//	VerifyWithFallback(ctx, primary during which the client leaves, s, 1s) => "", context.Canceled
func VerifyWithFallback(ctx context.Context, primary, secondary Verify, primaryShare time.Duration) (string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
