# Result Publish

**Level:** staff
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

`Fetch` races a unit of work against the caller's cancellation. Cancellation is not exceptional here — a closed browser tab cancels the request — so on a busy front end a large fraction of all work goroutines finish with nobody left to receive their result.

The code in [resultpublish.go](resultpublish.go) compiles and returns exactly the right values in both outcomes. Under load the process accumulates one permanently blocked goroutine per cancelled request. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Fetch` so that:

1. A completed work function returns its value with a nil error.
2. A cancelled caller receives `ctx.Err()` — `context.Canceled` or `context.DeadlineExceeded`.
3. A work goroutine whose caller has already given up can still publish its result and exit.
4. After 20_000 abandoned requests the goroutine count returns to its baseline.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Fetch(ctx, func() string { return "quote" })   => "quote", nil
```

**Example 2:**

```
Fetch(cancelledCtx, work)                      => "", context.Canceled
```

**Example 3:**

```
20_000 abandoned requests   => goroutine count back at baseline
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancellation ends the wait, not the work** | `select` returns; the goroutine behind it keeps running and still has to publish somewhere. |
| 2 | **Unbuffered send needs a receiver** | Once the caller has returned, nobody will ever receive — the send blocks forever. |
| 3 | **A one-slot buffer is the handshake** | It lets the producer publish and exit whether or not anyone is listening. |
| 4 | **Goroutine ceiling as the oracle** | The functional tests pass either way; only the leak assertion distinguishes them. |

## Hint

Write down where the work goroutine is, instruction by instruction, one microsecond after `Fetch` returned `context.Canceled`.

## Validate

```bash
make verify
go test -race ./...
```
