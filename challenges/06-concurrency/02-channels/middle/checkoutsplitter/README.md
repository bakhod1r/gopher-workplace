# Express Checkout Lane Splitter

**Level:** middle
**Topic:** 06-concurrency → 02-channels

## Context

Fulfilment runs two worker groups: a small, quick one for express orders and a larger one for standard. A single checkout stream feeds both, and an express order must never sit behind a queue of standard ones, so the stream is split onto two lanes before it reaches the workers.

## Task

Implement the stubbed function in [checkoutsplitter.go](checkoutsplitter.go) so that:

1. Express orders go to the first channel, standard orders to the second.
2. Each lane keeps the arrival order of its own orders.
3. Both channels are closed once `orders` is drained — including a lane that never saw an order.
4. No order is duplicated or lost.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  (o1,express),(o2,standard),(o3,express)
Output: express: o1 o3 | standard: o2
```

**Example 2:**

```
Input:  (o1,standard)
Output: express: (nothing) | standard: o1
```

**Example 3:**

```
Input:  (none)
Output: both lanes closed with nothing on them
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | One owner, two outputs | A single goroutine writes both lanes, so a single `defer` pair can close both — no coordination needed. |
| 2 | Stacked `defer`s | Both deferred closes run on the way out, in reverse order; either lane being empty changes nothing. |
| 3 | Consume both or deadlock | With unbuffered lanes, a consumer reading only express blocks the splitter on the first standard order. |
| 4 | Named return values | `(express, standard <-chan Order)` documents the lanes in the signature and hands back read-only views. |

## Hint

Make two bidirectional channels inside, spawn one goroutine with `defer close(fast)` and `defer close(slow)`, `range` the input, and send down whichever lane the `Express` flag selects.

## Validate

```bash
make verify
```
