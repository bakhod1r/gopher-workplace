# Warehouse Order Bridge

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

The shipping service receives orders as per-warehouse manifest batches, one batch at a time, and the label printer wants a single uninterrupted stream. Each batch arrives as its own channel, so the consumer would otherwise have to know about the sequence of channels. A bridge stage hides that: it consumes a channel of channels and republishes everything on one channel.

## Task

Implement the stubbed function in [orderbridge.go](orderbridge.go) so that:

1. Turn each batch into its own channel and send those channels, in order, over a channel of channels.
2. Bridge: drain each incoming channel fully before taking the next one, republishing on a single output channel.
3. Collect `label(order)` from the bridged stream, preserving batch order then within-batch order.
4. Closing `done` stops the producer, the bridge, and the collector with no goroutine left blocked.
5. Return an empty (non-nil) slice when there is nothing to ship.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  ShipManifests(open done, [["o1" "o2"] ["o3"]], label)
Output: ["lbl:o1" "lbl:o2" "lbl:o3"]
```

**Example 2:**

```
Input:  ShipManifests(open done, [nil ["o1"] []], label)
Output: ["lbl:o1"]
```

**Example 3:**

```
Input:  ShipManifests(closed done, [["o1"]], label)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Bridge pattern | `chan (<-chan T)` plus an inner drain loop turns a sequence of streams into one stream. |
| 2 | Channel of channels | The element type is itself a channel; sending one transfers ownership of a whole substream. |
| 3 | Buffered handoff | Filling a batch channel to `len(batch)` and closing it lets the producer move on without a reader. |
| 4 | or-done on both loops | The outer loop selects on `done` while receiving a stream; the inner loop selects on `done` while republishing. |

## Hint

Outer loop: `select` to receive the next stream (or `done`), returning when `chanStream` is closed. Inner loop: `for o := range stream`, republishing with `select { case <-done: return; case bridged <- o: }`.

## Validate

```bash
make verify
```
