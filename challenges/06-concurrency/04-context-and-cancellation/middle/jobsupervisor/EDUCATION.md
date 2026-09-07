# Supervise a Nightly Close: First Failure Stops Everyone

## Intuition

"First error cancels the rest" is three mechanisms that have to agree with each other. A cancellable context is the *broadcast* — one `cancel()` wakes every watcher. A `sync.Once` is the *arbiter* — many goroutines may fail, exactly one gets to be the reason. And a `WaitGroup` is the *fence* — it guarantees every goroutine has finished before the supervisor reads what they wrote, which is what makes the read race-free rather than merely lucky.

Building it once by hand is worth doing, because `errgroup.WithContext` is precisely this and nothing more. After this you know what the library is doing, and why `Wait` must be called before you trust the result.

## Approach

1. Guard on `ctx.Err()`; return early for an empty job list.
2. `runCtx, cancel := context.WithCancel(ctx)`; `defer cancel()`.
3. For each job: `wg.Add(1)`, and in the goroutine `defer wg.Done()` then `job.Run(runCtx)`.
4. On a non-nil error: `once.Do(func() { failedName, failedErr = job.Name, err; cancel() })`.
5. `wg.Wait()`, then return `failedName, failedErr`.

## Solution

```go
import (
	"context"
	"sync"
)

// Job is one task of the nightly close, run concurrently with its siblings.
type Job struct {
	Name string
	Run  func(ctx context.Context) error
}

// SuperviseNightlyClose runs every job of the nightly close at once and abandons
// the whole run as soon as one of them fails. The nightly close is atomic from
// the finance team's point of view: if the currency-rate job dies, the invoices
// built from those rates are worthless, so the siblings are cancelled rather
// than left to produce numbers nobody may use.
//
// It returns the name of the job that failed first together with its error, or
// ("", nil) when every job finished. Errors reported by jobs that merely
// noticed the cancellation are discarded — only the original failure is the
// story. If the run context is already finished no job is started.
//
// Examples:
//
//	SuperviseNightlyClose(ctx, [rates, invoices])          => "", nil
//	SuperviseNightlyClose(ctx, [rates(fails), invoices])   => "rates", the rates error
//	SuperviseNightlyClose(cancelled ctx, jobs)             => "", context.Canceled
func SuperviseNightlyClose(ctx context.Context, jobs []Job) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if len(jobs) == 0 {
		return "", nil
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg         sync.WaitGroup
		once       sync.Once
		failedName string
		failedErr  error
	)

	for _, job := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := job.Run(runCtx); err != nil {
				once.Do(func() {
					failedName, failedErr = job.Name, err
					cancel()
				})
			}
		}()
	}

	wg.Wait()

	return failedName, failedErr
}
```

## Walkthrough

- **Everything finishes.** Three goroutines, three nil errors, the `Once` never fires, and `defer cancel()` releases `runCtx` on the way out. The result is the zero value of both variables.
- **One job fails.** The failing job wins the `Once`, writes its name, and cancels. The two siblings — blocked on `<-jctx.Done()` — wake, return `context.Canceled`, and lose the `Once`, so their errors are dropped. That is deliberate: `context.Canceled` describes the consequence, not the cause. Note the result is identical whether the failing job is first or last in the slice, because position in the slice says nothing about scheduling order.
- **Already abandoned.** The guard means zero goroutines. Starting three goroutines to immediately discover the context is dead is pure waste, and it makes the started-jobs count non-deterministic.
- Reading `failedName` after `wg.Wait()` is safe: `Done` before `Wait` returns is a happens-before edge, which is why `go test -race` stays quiet.

## Pitfalls

- Recording the error but cancelling outside the `Once`: a sibling can then wake, fail on its own, and race for the "first failure" slot.
- Reading the result before `wg.Wait()` — a data race, and usually an empty answer.
- Passing `ctx` to `job.Run` instead of `runCtx`: `cancel()` fires into a context nobody is watching, and the siblings run to completion.
- Forgetting `defer cancel()` on the happy path: `runCtx` stays attached to its parent, and `go vet` will tell you so.
- Collecting errors into a shared slice without a mutex, "because they're appended from different jobs". Different goroutines, same slice header: that is the race.
- Returning `context.Canceled` from a sibling as the run's error, which makes every dashboard say "cancelled" and nobody ever finds the real failure.
