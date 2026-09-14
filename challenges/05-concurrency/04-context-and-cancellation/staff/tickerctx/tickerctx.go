// Package tickerctx — Gopher Workplace challenge.
package tickerctx

import (
	"context"
	"time"
)

// Poll calls check every interval until ctx ends, and reports how many checks it
// made.
//
// Health pollers outlive almost everything else in the process, so they are the
// last thing a shutdown waits for. One that cannot be stopped keeps the process
// alive past its grace period and keeps probing a dependency the operator is
// trying to take down.
//
// Examples:
//
//	Poll(ctx, 10*time.Millisecond, check)  => checks until ctx ends, then returns
func Poll(ctx context.Context, interval time.Duration, check func()) int {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	checks := 0

	// CHANGE CODE BELOW THIS LINE
	for range ticker.C {
		check()
		checks++
	}

	return checks
	// CHANGE CODE ABOVE THIS LINE
}
