# Document Index Batcher

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The indexer groups documents into batches and hands each batch to a pool of workers, which build the index entries. The batching stage keeps filling its buffer while the workers are still reading the batch it just handed over — that overlap is the point of the design.

The code in [batchbufferalias.go](batchbufferalias.go) compiles, flushes its final partial batch correctly, and produces index entries containing the wrong documents. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `IndexDocuments` so that:

1. Each batch a worker receives holds exactly the documents that were in it when it was sent.
2. The batches keep their sequence numbers and the summaries come back in batch order.
3. The run is clean under `go test -race`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
IndexDocuments(["a" "b" "c"], 2, 2, index) => ["0:a+b" "1:c"]
```

**Example 2:**

```
IndexDocuments(["a"], 5, 2, index) => ["0:a"]
```

**Example 3:**

```
IndexDocuments(nil, 2, 2, index) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Slices share memory** | A slice is a pointer, a length and a capacity; sending one sends a *view*, not a copy. |
| 2 | **`s[:0]` vs a new slice** | Reslicing to zero length keeps the same backing array — the next `append` overwrites what the reader is holding. |
| 3 | **Ownership handoff** | Once a value crosses a channel, the sender must not touch its memory again. |
| 4 | **Race, then wrong data** | `-race` reports the overlap; without it you get plausible-looking batches full of the wrong documents. |

## Hint

Where does `append` write when the slice still has spare capacity?

## Validate

```bash
make verify
go test -race ./...
```
