// Package replicalag — Gopher Workplace challenge.
package replicalag

import (
	"context"
	"time"
)

// LagUnknown is recorded for a replica that did not answer within its probe
// budget.
const LagUnknown = -1

// ProbeLag asks one replica how far behind the primary it is, in seconds.
type ProbeLag func(ctx context.Context, replica string) (int, error)

// SweepLag probes every replica in turn under its own probe budget and reports
// the lag it measured. A replica that blows its probe budget is recorded as
// LagUnknown and the sweep continues — but any other failure, and the sweep
// being abandoned by the caller, must stop the sweep and be reported.
//
// Examples:
//
//	SweepLag(ctx, 3 replicas, time.Second, ok probe)      => lag per replica, nil
//	SweepLag(ctx, 3 replicas, 0, probe honouring its ctx)  => LagUnknown per replica, nil
//	SweepLag(ctx, 3 replicas, time.Second, probe erroring) => partial map, errProbeRefused
func SweepLag(ctx context.Context, replicas []string, perProbe time.Duration, probe ProbeLag) (map[string]int, error) {
	lag := make(map[string]int, len(replicas))

	for _, replica := range replicas {
		probeCtx, cancel := context.WithTimeout(ctx, perProbe)
		seconds, err := probe(probeCtx, replica)
		cancel()

		if err != nil {
			// CHANGE CODE BELOW THIS LINE
			if ctx.Err() != nil {
				return lag, ctx.Err()
			}
			lag[replica] = LagUnknown
			continue
			// CHANGE CODE ABOVE THIS LINE
		}
		lag[replica] = seconds
	}
	return lag, nil
}
