# Pool Reuse

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The receipt renderer was allocating a byte buffer per receipt, so a `sync.Pool` was introduced and the allocation profile flattened beautifully. Since then a small fraction of receipts come out holding another customer's order number — a fraction that grows with the number of workers, and that nobody can reproduce on a single-worker rerun.

The code in [poolreuse.go](poolreuse.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RenderReceipts` so that:

1. Every receipt is exactly `"receipt:" + order`.
2. It holds for 200,000 orders rendered by 2, 8 and 32 workers over the shared pool — the graded constraint.
3. `go test -race` reports no data race.
4. The pooling still works: one buffer per worker in flight, not one per receipt.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
RenderReceipts([]string{"o1"}, 1) => ["receipt:o1"]
```

**Example 2:**

```
RenderReceipts(nil, 4)            => []
```

**Example 3:**

```
RenderReceipts([]string{"o1"}, 0) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Put` transfers ownership** | After `Put`, another goroutine may `Get` that exact buffer and start writing to it. Your slice header still points at those bytes. |
| 2 | **`string(b)` reads the bytes at conversion time** | The copy happens when the conversion runs, not when the slice was built — so it must happen before you give the buffer away. |
| 3 | **`sync.Pool` is a cache, not a queue** | It hands the same object to whoever asks next; correctness depends entirely on the ownership discipline around it. |
| 4 | **`-race` sees it** | The write by the new owner against your read is unsynchronised, and the detector reports both stacks. |

## Hint

Between `Put` and the conversion, which goroutine owns those bytes?

## Validate

```bash
make verify
go test -race ./...
```
