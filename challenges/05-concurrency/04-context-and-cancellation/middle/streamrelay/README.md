# Never Block on the Feed Alone

**Level:** middle
**Topic:** 06-concurrency → 04-context-and-cancellation

## Context

A server-sent-events endpoint holds one HTTP connection open per subscriber and pushes deploy events as they arrive. The feed is quiet most of the time, and subscribers close their laptops without saying goodbye. A relay that only ever waits on the feed channel parks a goroutine on a connection that no longer exists — until the next event arrives, which may be hours later, or never. Every such loop must wait on the feed **and** the subscriber's context at the same time.

## Task

Implement the exported function(s) in [streamrelay.go](streamrelay.go) so that:

1. At the top of each iteration, return `(delivered, ctx.Err())` if the subscriber's context is finished.
2. `select` on two arms: a receive from `feed`, and `<-ctx.Done()`.
3. On `<-ctx.Done()` return `(delivered, ctx.Err())`.
4. On a receive, a closed feed (`ok == false`) ends the relay with `(delivered, nil)`; otherwise push the event.
5. Return the writer's error as-is on failure, and count an event as delivered only after a successful push.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  RelayEvents(live ctx, feed of 3 events then closed, push)
Output: 3, nil
```

**Example 2:**

```
Input:  RelayEvents(live ctx, open feed, push whose subscriber leaves after event 2)
Output: 2, context.Canceled   (push called twice)
```

**Example 3:**

```
Input:  RelayEvents(cancelled ctx, idle open feed, push)
Output: 0, context.Canceled   (would block forever without the Done arm)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`select` with `<-ctx.Done()`** | The standard shape for making any blocking channel operation cancellable. |
| 2 | **`v, ok := <-ch`** | A closed channel is always ready; the `ok` flag is what separates "feed finished" from "event received". |
| 3 | **Guarding before the select** | When both arms can be ready, `select` picks at random. A cheap `ctx.Err()` check first makes cancellation win deterministically. |

## Hint

Two exits mean two errors: a closed feed is `nil`, a done context is `ctx.Err()`.

## Validate

```bash
make verify
```
