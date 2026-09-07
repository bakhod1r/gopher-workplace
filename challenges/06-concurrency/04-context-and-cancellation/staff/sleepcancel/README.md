# Sleep Cancel

**Level:** staff
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Retry backoffs grow into seconds, and during a rolling restart every worker in the fleet is somewhere inside one. A backoff that cannot be interrupted turns a two-second drain into a thirty-second one — long enough that the orchestrator stops waiting and kills the process, taking the in-flight work with it.

The code in [sleepcancel.go](sleepcancel.go) compiles and waits for exactly the right amount of time. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Backoff` so that:

1. An uninterrupted backoff waits the full duration and returns `nil`.
2. A cancel during the wait returns `context.Canceled` immediately.
3. An already-done context returns without waiting.
4. 500 workers inside a five-second backoff all drain as soon as the shutdown starts.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Backoff(ctx, 30ms)                    => nil after ~30ms
```

**Example 2:**

```
cancel() 20ms into a 5s backoff       => context.Canceled, at once
```

**Example 3:**

```
already-cancelled ctx                  => context.Canceled, no wait
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`time.Sleep` is uninterruptible** | Nothing can wake that goroutine early — not cancellation, not shutdown. |
| 2 | **Waiting as a channel** | `time.NewTimer` turns the wait into a `select` arm you can race against `ctx.Done()`. |
| 3 | **`Timer.Stop`** | Releases the timer when the context wins, instead of leaving it to fire into nothing. |
| 4 | **Drain time is a budget** | The orchestrator's grace period is the real deadline for every worker's shutdown path. |

## Hint

While the goroutine is inside the wait, what is it watching? Add the context to that answer.

## Validate

```bash
make verify
go test -race ./...
```
