// Package failfastretrybug — Gopher Workplace challenge.
package failfastretrybug

import (
	"errors"
	"time"
)

// ErrExhausted wraps the last error when every attempt has been used up.
var ErrExhausted = errors.New("failfastretrybug: retries exhausted")

// permanentError marks a failure that no amount of retrying can fix: a rejected
// credential, a malformed request, a resource that does not exist. Retrying one
// is not merely useless — it multiplies the damage, because each attempt costs
// another call, another audit line and another lockout counter.
type permanentError struct {
	err error
}

func (e permanentError) Error() string { return "permanent: " + e.err.Error() }
func (e permanentError) Unwrap() error { return e.err }

// Permanent marks err as not worth retrying. A nil error stays nil.
//
// Examples:
//
//	Permanent(ErrBadCredentials)  // Retry gives up immediately
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return permanentError{err: err}
}

// IsPermanent reports whether err — or anything it wraps — was marked Permanent.
//
// Examples:
//
//	IsPermanent(Permanent(errAuth))                     => true
//	IsPermanent(fmt.Errorf("call: %w", Permanent(e)))   => true
//	IsPermanent(errTimeout)                             => false
func IsPermanent(err error) bool {
	var p permanentError
	return errors.As(err, &p)
}

// Policy describes how a Retry behaves.
type Policy struct {
	// MaxAttempts is the total number of attempts, including the first.
	MaxAttempts int
	// Backoff is the delay before attempt n+1; it is passed to Sleep.
	Backoff time.Duration
	// Sleep waits. Tests replace it; production passes time.Sleep.
	Sleep func(d time.Duration)
}

// Result reports what a Retry did.
type Result struct {
	// Attempts is how many times op was called.
	Attempts int
	// Slept is every delay that was waited out, in order.
	Slept []time.Duration
}

// CHANGE CODE BELOW THIS LINE

// Retry calls op until it succeeds or the policy runs out, and reports what
// happened.
//
// A permanent failure ends the attempt immediately: it is returned as-is, on the
// first attempt that produces it, with no further calls and no sleeping. Only a
// transient failure is worth another attempt — that is the whole distinction the
// Permanent marker exists to carry.
//
// When every attempt is used up, the last error is returned wrapped in
// ErrExhausted, so a caller can tell "gave up" from "refused".
//
// Examples:
//
//	Retry(policy, alwaysFailsPermanently) => Result{Attempts: 1}, the error itself
//	Retry(policy, alwaysFailsTemporarily) => Result{Attempts: MaxAttempts}, ErrExhausted
//	Retry(policy, succeedsOnThirdTry)     => Result{Attempts: 3}, nil
func Retry(p Policy, op func(attempt int) error) (Result, error) {
	var res Result
	var last error

	for attempt := 1; attempt <= p.MaxAttempts; attempt++ {
		res.Attempts++
		last = op(attempt)
		if last == nil {
			return res, nil
		}
		if attempt < p.MaxAttempts {
			res.Slept = append(res.Slept, p.Backoff)
			if p.Sleep != nil {
				p.Sleep(p.Backoff)
			}
		}
	}

	return res, errors.Join(ErrExhausted, last)
}

// CHANGE CODE ABOVE THIS LINE
