# Asking the Wrong Context Who Failed

## Intuition

A per-probe deadline expiring and the sweep being abandoned are two different events on two different contexts. Testing the *parent* answers only the second question, so every failure the parent survived — a refusal, a bad response, a dead replica — falls through into the "timed out, carry on" branch and is quietly averaged into the dashboard.

## Approach

1. Classify the probe's own error: `errors.Is(err, context.DeadlineExceeded)` means it missed its budget.
2. Guard that branch with `ctx.Err() == nil`, so a sweep-level cancellation is not mistaken for a probe timeout.
3. In that case record `LagUnknown` and continue.
4. Otherwise return the error as it is, along with the lags measured so far.

## Solution

```go
// Package replicalag — Gopher Workplace challenge.
package replicalag

import (
	"context"
	"errors"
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
			if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
				lag[replica] = LagUnknown
				continue
			}
			return lag, err
		}
		lag[replica] = seconds
	}
	return lag, nil
}
```

## Walkthrough

- `replica_refuses_the_probe` measures replica-0, then replica-1 returns `errProbeRefused`.
- The defect asks `ctx.Err()`, which is nil — the sweep is fine — and records replica-1 as `LagUnknown`, then probes replica-2 as if nothing happened.
- Inspecting `err` instead, the refusal does not match `context.DeadlineExceeded`, so the sweep stops with `errProbeRefused` after two probes.
- `probe_budget_too_small` still works: `perProbe` of zero makes each probe context expire on creation, so every replica is recorded as `LagUnknown` and the sweep completes.

## Pitfalls

- The defect: the failure branch inspects the parent `ctx.Err()` instead of the probe's own error. Fix: classify `err`, keeping `ctx.Err() == nil` as the guard.
- Dropping the `ctx.Err() == nil` guard: an abandoned sweep would then record `LagUnknown` for every remaining replica.
- Comparing with `err == context.DeadlineExceeded`, which misses a wrapped error from a real client.
- Recording `0` for an unmeasured replica — indistinguishable from a perfectly caught-up one.
