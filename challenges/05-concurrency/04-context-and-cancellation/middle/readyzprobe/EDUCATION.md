# A Readiness Probe That Checks Everything

## Intuition

Almost every concurrent fan-out you write should stop early on failure — the work is wasted once the answer is doomed. A readiness probe is the exception that teaches the rule. Its output *is* the diagnosis, so a failure makes the remaining checks more valuable, not less. Cancelling them would leave the operator with one name out of three and a restart of the wrong service.

The other half is containment. The kubelet gives the endpoint a couple of seconds; a dependency that accepts connections and never answers must not spend that budget on everyone's behalf. Each check therefore gets its own `WithTimeout` derived from the probe context: bounded individually, still bounded collectively by the parent.

## Approach

1. Guard on `ctx.Err()`; empty check list is trivially ready.
2. `results := make([]Result, len(checks))`.
3. One goroutine per check, `wg.Add(1)` before it and `defer wg.Done()` inside.
4. Inside: `checkCtx, cancel := context.WithTimeout(ctx, perCheck)`, `defer cancel()`, then `results[i] = Result{check.Name, check.Probe(checkCtx)}`.
5. `wg.Wait()`, then fold the results into a single `ready` boolean.

## Solution

```go
import (
	"context"
	"sync"
	"time"
)

// Check verifies one dependency of this service.
type Check struct {
	Name  string
	Probe func(ctx context.Context) error
}

// Result is one dependency's verdict, reported in the order the checks were
// configured so the /readyz body is stable between scrapes.
type Result struct {
	Name string
	Err  error
}

// RunReadinessProbe answers /readyz by checking every dependency at once. Unlike
// a fan-out that aborts on the first failure, a readiness probe must run all of
// them: an operator staring at a failing pod needs the whole picture, not the
// name of whichever dependency happened to fail first.
//
// Each check gets its own sub-deadline carved from the probe budget, so one
// hanging dependency cannot keep the kubelet waiting on the whole endpoint. The
// probe returns the per-check results in configuration order plus true when
// every dependency is healthy; a finished caller context returns nil results
// and ctx.Err().
//
// Examples:
//
//	RunReadinessProbe(ctx, [db, cache], time.Second) => [{db nil} {cache nil}], true, nil
//	RunReadinessProbe(ctx, [db, cache broken], 1s)   => [{db nil} {cache err}], false, nil
//	RunReadinessProbe(cancelled ctx, checks, 1s)     => nil, false, context.Canceled
func RunReadinessProbe(ctx context.Context, checks []Check, perCheck time.Duration) ([]Result, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	if len(checks) == 0 {
		return nil, true, nil
	}

	results := make([]Result, len(checks))

	var wg sync.WaitGroup
	for i, check := range checks {
		wg.Add(1)
		go func() {
			defer wg.Done()

			checkCtx, cancel := context.WithTimeout(ctx, perCheck)
			defer cancel()

			results[i] = Result{Name: check.Name, Err: check.Probe(checkCtx)}
		}()
	}
	wg.Wait()

	ready := true
	for _, result := range results {
		if result.Err != nil {
			ready = false
			break
		}
	}

	return results, ready, nil
}
```

## Walkthrough

- **All healthy.** Three goroutines write three indices; `ready` stays true. The results come back in configuration order because the index, not the completion time, decides the position.
- **One down.** The failing dependency is recorded and the other two still ran — the test counts probes precisely to prove nothing was cancelled. Everything about this differs from the errgroup puzzles in this topic, and deliberately so.
- **Everything down.** Both errors survive. A probe that reported only the first would send the operator on a single-threaded hunt.
- **Hanging dependency.** With `perCheck` of zero every check context is born expired; the honest probe reports `context.DeadlineExceeded` for itself while the fast check still answers normally. One slow dependency degrades one line of the report, not the endpoint.
- **Scrape cancelled.** No goroutines, no results, and `ready` is false — an unanswerable probe is never a "yes".
- The concurrent writes to distinct `results[i]` need no mutex, and `wg.Wait()` is the happens-before edge that makes the subsequent read of the whole slice safe. `defer cancel()` sits inside the goroutine, where its scope really is one check.

## Pitfalls

- Reaching for `errgroup.WithContext` out of habit: the first failure would cancel the siblings and the report would be incomplete exactly when it matters.
- Deriving one shared `WithTimeout` for all checks instead of one each — then a single hanging dependency consumes the whole probe budget.
- Appending results from the goroutines: a data race, and a report whose line order changes between scrapes.
- Returning `ready = true` when the check list is empty *and* results were expected. Here an empty list genuinely means "nothing to check"; a service that silently loses its check registration would report ready forever, which is worth guarding at the registration site.
- Treating `context.DeadlineExceeded` from a check as a probe-level error and returning it in the third return value — it is that dependency's verdict, not the endpoint's.
