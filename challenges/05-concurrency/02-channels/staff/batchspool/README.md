# Bulk Index Batch Spool

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The bulk indexer wants documents in fixed-size batches, so the spooler accumulates them into a slice and sends it downstream when it is full. The indexer does not consume a batch and forget it: it **keeps** the slice, retries it on failure, and may write batches out of order.

The spooler was written to reuse its accumulator — `batch = batch[:0]` after each send — because allocating a new slice per batch looked wasteful. Reslicing to zero length does not release the backing array, and the batch that was just handed downstream is a slice header pointing straight at it.

The code in [batchspool.go](batchspool.go) compiles and produces batches of exactly the right shapes. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Batch` so that:

1. Batches have the right sizes: full batches of `size`, plus whatever is left at the end.
2. A batch the consumer **holds on to** still contains the documents it was sent, however many batches follow it.
3. Two batches never share a backing array — rewriting one must not disturb another.
4. 100,000 documents batch with a **bounded goroutine count** (`runtime.NumGoroutine()`).
5. The spooler allocates **per batch, not per document** (`testing.AllocsPerRun`).

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Batch(in, out, 2) with 5 docs => batches of 2, 2 and 1
```

**Example 2:**

```
held := collect(out); held[0][0].ID  => still the first document, always
```

**Example 3:**

```
Batch(in, out, 0) => size collapses to 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A slice is a header** | Sending a `[]Doc` copies pointer/len/cap — the elements stay exactly where they were. |
| 2 | **`s[:0]` keeps the array** | Reslicing changes the length, not the storage; the next `append` overwrites index 0. |
| 3 | **Ownership transfer** | Once a slice is sent, its backing array belongs to the receiver; the sender may not write to it again. |
| 4 | **Aliasing through channels** | Channels give ordering, not isolation. Reference types share memory across the hand-off. |
| 5 | **Allocation granularity** | One array per batch is the correct cost; `size` documents amortise it. |

## Hint

After `out <- batch`, ask which memory the very next `append` writes into — and who else is currently holding a slice header that points at it.

## Validate

```bash
make verify
go test -race ./...
```
