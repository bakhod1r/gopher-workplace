# Shipment Tracker

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

The order page shows a live carrier status for every shipment in an order batch. The carrier's API grants only a few concurrent sessions per account, so no matter how many shipments a batch holds, the tracker runs a fixed pool of workers. A tracking number the carrier does not recognise renders as "unknown" rather than failing the page.

## Task

Implement the exported function(s) in [shipmenttracker.go](shipmenttracker.go) so that:

1. Pre-size `statuses` with `make([]string, len(ids))` — worker writes go to `statuses[i]`.
2. Spawn exactly `workers` goroutines (clamped to at least one, and never more than there are shipments).
3. Feed indices over a `jobs` channel from a single producer goroutine that **owns** the channel and closes it when the input is exhausted.
4. Each worker `range`s over `jobs` until it is closed, writing `"unknown"` on a lookup error.
5. `wg.Wait()` before returning, so no lookup is still in flight; return an empty non-nil slice for no shipments.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  TrackShipments([]string{"1Z1", "1Z2"}, 2, track)
Output: [delivered delivered]
```

**Example 2:**

```
Input:  TrackShipments([]string{"1Z1", "void", "1Z3"}, 2, track)
Output: [delivered unknown delivered]
```

**Example 3:**

```
Input:  TrackShipments(nil, 4, track)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fixed worker pool** | Goroutine count follows the resource limit, not the input size. |
| 2 | **Channel ownership** | Exactly one goroutine sends and closes; the workers only receive. |
| 3 | **`range` over a channel** | The loop ends when the channel is closed and drained — that is the shutdown signal. |
| 4 | **Per-index result slots** | Workers pull indices, so ordering comes from the slot, not from the queue. |

## Hint

Send the *index*, not the id — then the worker knows both which shipment to look up and where its answer belongs.

## Validate

```bash
make verify
```
