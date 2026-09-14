# Cancelled Requests Keep Burning CPU Until Their Queue Runs Out

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A request times out at the edge after 200ms. The client is gone, the handler has returned an error, and the CPU profile shows the work for that request still running a minute later. During an incident the effect compounds: every timed-out request leaves its full queue behind, so the machine spends its capacity on results nobody will read and the next requests time out too.

## Task

Fix the single planted bug in [fanoutcancelbug.go](fanoutcancelbug.go):

1. Find and fix the one bug so a worker stops taking new work once `ctx` is done.
2. An uncancelled fan-out must still return every result in input order.
3. `FanOut` must still return only after every goroutine it started has exited.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  FanOut(background, [1 2 3 4], 3, v*2)
Output: [2 4 6 8], nil
```

**Example 2:**

```
Input:  FanOut(cancelled, [1 2 3], 2, identity)
Output: nil, context.Canceled
```

**Example 3:**

```
Input:  FanOut(ctx, 100000 items, 4, f); cancel after the 50th call
Output: nil, context.Canceled — f is called a handful of times more, not 100000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancellation is cooperative** | Nothing stops a running goroutine; the goroutine has to look at `ctx.Done()`. |
| 2 | **A queued job is not a committed job** | Work already in the channel must still be checked against the deadline before it runs. |
| 3 | **Non-blocking select** | `select` with a `default` tests `ctx.Done()` without waiting on it. |

## Hint

The worker loop only ever asks the channel a question, never the context.

## Validate

```bash
make verify
```
