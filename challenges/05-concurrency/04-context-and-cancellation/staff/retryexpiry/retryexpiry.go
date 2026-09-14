// Package retryexpiry — Gopher Workplace challenge.
package retryexpiry

import (
	"context"
	"errors"
)

// ErrUnavailable is the transient backend failure worth retrying.
var ErrUnavailable = errors.New("retryexpiry: backend unavailable")

// Do calls attempt until it succeeds, until the attempts run out, or until the
// caller's context ends — whichever comes first.
//
// Retrying is only ever worth it while somebody is still waiting for the answer.
// Once the caller has gone, every further attempt is load the backend receives
// during an incident on behalf of a client that has already given up and, very
// likely, retried through the load balancer.
//
// Do reports the last error, or the context's error if the caller went away.
//
// Examples:
//
//	caller cancels during attempt 1  => context.Canceled, no attempt 2
func Do(ctx context.Context, attempts int, attempt func(ctx context.Context) error) error {
	var err error

	for i := 0; i < attempts; i++ {
		err = attempt(ctx)
		if err == nil {
			return nil
		}

		// CHANGE CODE BELOW THIS LINE
		if !errors.Is(err, ErrUnavailable) {
			return err
		}
		// CHANGE CODE ABOVE THIS LINE
	}

	return err
}
