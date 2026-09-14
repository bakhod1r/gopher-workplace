// Package decorateretry — Gopher Workplace challenge.
package decorateretry

import "errors"

// ErrGaveUp wraps the last failure when every attempt was used up.
var ErrGaveUp = errors.New("decorateretry: gave up")

// Op is the operation being decorated.
type Op func(req string) (string, error)

// Permanent marks an error as not worth retrying.
type Permanent struct{ Err error }

// Error implements error.
func (p Permanent) Error() string { return "permanent: " + p.Err.Error() }

// Unwrap exposes the underlying error.
func (p Permanent) Unwrap() error { return p.Err }

// Retry decorates op so that it is attempted up to attempts times.
//
// Rules:
//   - the first success is returned immediately, with the error nil;
//   - an error wrapped in Permanent stops retrying at once and is returned as-is;
//   - when every attempt fails, the returned error wraps both ErrGaveUp and the
//     last failure, so errors.Is matches either;
//   - attempts below 1 is treated as 1;
//   - *calls, when non-nil, counts how many times op actually ran.
//
// Examples:
//
//	Retry(flaky, 3, &n)("x")       => "x", nil with n == 2 when the 2nd try works
//	Retry(alwaysFails, 2, &n)("x") => "", error matching ErrGaveUp and the failure
func Retry(op Op, attempts int, calls *int) Op {
	// TODO(candidate): return the decorated operation.
	panic("not implemented")
}
