# Cause Chain

## Intuition

`context.WithCancelCause` already implements exactly the policy this domain wants: the first call to the cancel function records the cause, and every later call is a no-op. The reason is not arbitrary — the first cancellation is the one that actually stopped the work; everything after it is bookkeeping arriving at a corpse.

The planted bug shadows that with a hand-kept `last` field, updated unconditionally by both `Fail` and `Shutdown`. Nothing about it looks dangerous: it is documented as a debug aid, and it is stored in an `atomic.Value` so it is not even a data race. But `Cause` prefers it, so the answer flips from "the reason it died" to "the most recent thing that touched it".

At single-job scale you cannot see it. At fleet scale a deploy rewrites the cause of every job that failed before the sweep reached it, and the incident report says the deploy killed them.

## Approach

1. Ask the context, which is the component that actually made the decision.
2. `context.Cause(j.ctx)` returns nil while the job is live, and the first recorded reason afterwards.
3. Leave `last` alone — it is genuinely useful in debug logs; it just must not be the source of truth.

## Solution

```go
func (j *Job) Cause() error {
	return context.Cause(j.ctx)
}
```

## Walkthrough

- `failed_once` and `shutdown_only` pass with the bug in place: with a single cancellation, the shadow field and the context agree.
- `fail_then_shutdown` is the discriminator — the buggy version returns `ErrShutdown` for a job that died of a quota breach.
- `two_failures` shows the same rule inside one code path: the second `Fail` must not overwrite the first, which is what `WithCancelCause` guarantees for free.
- The pressure test sweeps 100_000 jobs, a third of which failed independently first. Every one of them must still name its own cause, and the goroutine count is settled with a bounded yield loop to confirm the sweep released its bookkeeping.
- `Err()` is asserted separately: the *error* is always `context.Canceled`; only the *cause* carries the domain reason.

## Pitfalls

- Keeping a parallel copy of state the standard library already tracks — it drifts the moment there are two writers.
- Using `errors.Is(ctx.Err(), …)` to recover a reason: `Err()` is only ever `Canceled` or `DeadlineExceeded`.
- Storing the cause under a mutex instead of an atomic and believing that fixes it: the defect is a policy bug, not a race.
- Calling `cancel(nil)`: the cause then becomes `context.Canceled`, losing the reason entirely.
