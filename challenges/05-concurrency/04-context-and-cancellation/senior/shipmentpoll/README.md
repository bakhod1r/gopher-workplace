# A Poll That Stopped Without Saying Why

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Shipments are polled until the carrier reports delivery. The caller re-queues anything that did not finish, using the returned error to tell "still moving" from "done". Since the last release, abandoned polls come back with a nil error and the shipments are quietly marked complete at their last known status.

The code in [shipmentpoll.go](shipmentpoll.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `PollShipment` so that:

1. A shipment that reaches `"delivered"` returns that status and a nil error.
2. A poll ended by its context returns the last status seen and `ctx.Err()`.
3. A shut-down ticker returns `ErrPollingStopped`.
4. A carrier error is returned unchanged, with the last good status.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  PollShipment(ctx, ticks, carrier reporting delivered)
Output: "delivered", nil
```

**Example 2:**

```
Input:  PollShipment(ctx, ticks, carrier stuck in transit, poll abandoned)
Output: "out_for_delivery", context.Canceled
```

_Explanation:_ the caller must re-queue this one.

**Example 3:**

```
Input:  PollShipment(ctx, closed ticks, carrier)
Output: "unknown", ErrPollingStopped
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Reporting the reason** | `ctx.Err()` is the difference between "finished" and "gave up". |
| 2 | **`select` over `Done` and work** | The cancellation arm is a real outcome and needs a real return value. |
| 3 | **Terminal vs interim state** | Only the carrier can say "delivered"; the poller must never imply it. |

## Hint

Two arms of this `select` return. Compare what each of them tells the caller about what happened.

## Validate

```bash
make verify
go test -race ./...
```
