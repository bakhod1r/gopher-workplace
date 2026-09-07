# Batch Flush

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

Records are batched for the writer and leave on whichever comes first: a full batch, or the flush interval. The interval is the product's latency promise — under steady traffic that never fills a batch, records must still be written within `every`.

The code in [batchflush.go](batchflush.go) compiles, batches by size, keeps order, and flushes the tail on close. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Flusher` so that:

1. A batch leaves as soon as it holds `size` records, in order.
2. A partial batch leaves within roughly `every` of the last flush, even while records keep arriving.
3. The final partial batch is flushed when the input closes.
4. 200ms of steady traffic against a 20ms interval produces several batches, not one.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Flusher(closed(0..7), 4, 1h)               => [0 1 2 3], [4 5 6 7]
```

**Example 2:**

```
Flusher(closed(0..8), 4, 1h)               => [0 1 2 3], [4 5 6 7], [8]
```

**Example 3:**

```
Flusher(one record every 2ms, 1000, 20ms)  => a batch about every 20ms
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`time.After` in a `select`** | Evaluated on *every* pass — each iteration starts a brand-new timer. |
| 2 | **Timer starvation** | A busy arm resets the clock forever, so the deadline arm never wins. |
| 3 | **`time.Timer` + `Reset`** | One timer, created once, restarted deliberately after each flush. |
| 4 | **Latency bounds are contracts** | "Eventually, at close" is not the same promise as "within `every`". |

## Hint

The channel arm fires every 2ms. What happens to the timer created by the *other* arm each time that one wins?

## Validate

```bash
make verify
go test -race ./...
```
