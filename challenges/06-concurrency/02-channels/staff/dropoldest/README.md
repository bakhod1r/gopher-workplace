# Drop Oldest

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The sink is the bounded hand-off between the metrics collector and the exporter. When the exporter falls behind it must neither block the collector nor grow without bound — it drops. *Which* sample it drops is the design: the dashboard shows the current state of the system, so the newest samples are the valuable ones and the oldest are the ones to discard.

The code in [dropoldest.go](dropoldest.go) compiles, never blocks, and never exceeds its bound. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Offer` so that:

1. While there is room, every sample is buffered in order.
2. When the sink is full, the oldest buffered sample is discarded to make room for the new one.
3. `Offer` never blocks, and the sink never holds more than `capacity` samples.
4. After 500_000 samples into a 128-slot sink, the sink holds the last 128.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
NewSink(2); Offer(1); Offer(2); Offer(3)  => holds 2,3
```

**Example 2:**

```
NewSink(3); Offer(0..2)                   => holds 0,1,2
```

**Example 3:**

```
NewSink(1); Offer(0..4)                   => holds 4
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Non-blocking send** | `select` + `default` is how you offer without waiting. |
| 2 | **Non-blocking receive** | The same shape in reverse is how you make room without waiting. |
| 3 | **Which end you drop** | Drop-newest and drop-oldest are both bounded; only one of them is this product. |
| 4 | **Retry after eviction** | A concurrent exporter may refill the slot you just freed, so the enqueue is a loop, not one shot. |

## Hint

The `default` arm knows the buffer is full. Freeing a slot is the same `select` trick applied to the *receive* side — what would you do with the slot once it is free?

## Validate

```bash
make verify
go test -race ./...
```
