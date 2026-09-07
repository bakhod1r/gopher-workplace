// Package errclassify — Gopher Workplace challenge.
package errclassify

import (
	"context"
	"errors"
)

// Kind is how the retry layer treats a failed call.
type Kind int

const (
	// KindNone means the call succeeded.
	KindNone Kind = iota
	// KindTimeout means the call ran out of time: retry it, with backoff.
	KindTimeout
	// KindCanceled means the caller went away: do not retry, do not log an error.
	KindCanceled
	// KindOther is a genuine failure from the backend: surface it.
	KindOther
)

// ErrBackend is a plain backend failure.
var ErrBackend = errors.New("errclassify: backend refused the request")

// Classify decides how a failed call should be treated. Errors reach it wrapped
// in whatever context the layers below added — "shard 7: query users: %w" — so
// the classification has to see through those layers.
//
// Getting this wrong is expensive in both directions: a cancelled request
// retried is load nobody asked for, and a timeout classified as a client
// cancellation is an outage that never pages anyone.
//
// Examples:
//
//	Classify(nil)                                     => KindNone
//	Classify(fmt.Errorf("shard 7: %w", ctx.Err()))    => KindTimeout, for a deadline
func Classify(err error) Kind {
	if err == nil {
		return KindNone
	}

	// CHANGE CODE BELOW THIS LINE
	switch err {
	case context.DeadlineExceeded:
		return KindTimeout
	case context.Canceled:
		return KindCanceled
	}
	return KindOther
	// CHANGE CODE ABOVE THIS LINE
}
