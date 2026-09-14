# DNS Resolver Race

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The service resolver queries every configured upstream at once and uses whichever answers first; the rest are cancelled. Each in-flight lookup holds a UDP socket, so a lookup goroutine that outlives its query is a leaked file descriptor as well as a leaked stack.

The code in [dnsfirstwin.go](dnsfirstwin.go) compiles and returns the right answers, and it leaks a goroutine for every resolver that answers a fraction too late. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `FirstAnswer` so that:

1. The first answer is returned, and the remaining resolvers are cancelled.
2. The function does not return until every resolver goroutine has finished — including one that was in the middle of publishing its own answer.
3. `ErrAllResolversFailed` when nobody answers; `ctx.Err()` when the caller's context is already finished.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
FirstAnswer(live ctx, "svc", ["dead-a" "ok-b"], lookup) => "ok-b:1.2.3.4", nil
```

**Example 2:**

```
FirstAnswer(live ctx, "svc", ["dead-a"], lookup) => "", ErrAllResolversFailed
```

**Example 3:**

```
FirstAnswer(cancelled ctx, "svc", ["ok-a"], lookup) => "", context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Losers of a race** | Cancelling is not enough: a goroutine already blocked on an unbuffered send is not watching the context. |
| 2 | **Drain to unblock** | Ranging the result channel to close lets every late sender complete and exit. |
| 3 | **The closer goroutine** | `wg.Wait(); close(answers)` is what turns "drain" into a loop that terminates. |
| 4 | **Single receive vs range** | One `<-ch` takes one value and abandons the rest of the producers. |

## Hint

Several resolvers may answer. How many of those answers does the current code ever receive?

## Validate

```bash
make verify
go test -race ./...
```
