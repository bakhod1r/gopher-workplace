# Bulk Index Batch Spool

## Intuition

`batch = batch[:0]` is the standard way to reuse a slice, and it is completely correct — as long as nobody else is looking at the elements. It sets the length to zero while keeping the same backing array, so the next `append` writes over index 0, then index 1, and so on.

Sending the slice on a channel is precisely the case where somebody else *is* looking. A channel copies the value you send, and the value of a slice is its three-word header: pointer, length, capacity. The elements are not copied and cannot be — they live in the array the pointer refers to. So the consumer now holds a window onto the very array the producer is about to refill.

The result is a bug with a distinctive signature: the batch shapes are all correct, the document count is correct, and the *contents* are wrong — a consumer holding ten batches finds that all ten show the last ten documents. If the consumer processes each batch immediately and drops it, everything looks fine; the failure appears only for the consumer that keeps them, which is exactly what a retrying indexer does.

Note there is no data race report to help you here when the consumer reads after the producer has finished. Ownership violations are not always races; sometimes they are just silently wrong data.

## Approach

1. Allocate a fresh accumulator for each batch instead of reusing the old array.
2. Send the full batch, then `batch = make([]Doc, 0, size)` — the sent slice keeps its own storage, and the spooler writes into new memory.
3. The trailing partial batch needs no special treatment: it is the current accumulator, and nothing is appended after it is sent.
4. The cost is one array per batch, amortised over `size` documents — which is what the allocation budget grades.

## Solution

```go
// Package batchspool — Gopher Workplace challenge.
package batchspool

// Doc is one document queued for bulk indexing.
type Doc struct {
	ID   string
	Body string
}

// Batch groups documents into fixed-size batches and sends each one to out,
// flushing whatever is left over when in is drained. The indexer downstream
// keeps the batches it receives — it retries them, and writes them out of order
// — so every batch handed over must stay exactly as it was sent.
//
// Examples:
//
//	Batch(in, out, 2) with 5 docs => batches of 2, 2 and 1
//	Batch(in, out, 0)             => size collapses to 1
func Batch(in <-chan Doc, out chan<- []Doc, size int) {
	if size < 1 {
		size = 1
	}
	batch := make([]Doc, 0, size)
	for d := range in {
		batch = append(batch, d)
		if len(batch) == size {
			out <- batch
			batch = make([]Doc, 0, size)
		}
	}
	if len(batch) > 0 {
		out <- batch
	}
	close(out)
}
```

## Walkthrough

- `TestBatchShapes` passes under the planted code — every batch has the right length. That is the point: shape is preserved, content is not, so a test that only counts is no test at all here.
- `TestHeldBatchesKeepTheirContents` collects all 500 batches and then walks them, expecting `doc-0` through `doc-1999` in order. Under the planted code every held batch aliases the same array, so all 500 show the final four documents and the very first comparison fails — deterministically, with no timing involved.
- `TestBatchesDoNotShareStorage` states the aliasing directly: it rewrites every element of batch 0 the way a retry would, then checks batch 1 is untouched. Shared storage makes the rewrite visible in the other batch.
- `TestScaleAndGoroutineCeiling` runs 100,000 documents, spot-checking held batches from the start, middle and end of the run, while bounding `runtime.NumGoroutine()` — so "copy each batch in a goroutine before sending" is not a way out.
- `TestAllocationBudget` allows one slice per *batch* plus fixed overhead. Copying per document, or sending each document individually, blows through it; so does the tempting `append([]Doc(nil), batch...)` *plus* keeping the reused accumulator, which allocates twice.

## Pitfalls

- **`batch = batch[:0]` after sending.** The planted defect: same array, new contents, silently corrupting every batch already handed over.
- **`copy` into a fresh slice at the consumer.** Fixes the symptom in one consumer and leaves the API booby-trapped for the next; the producer is the party violating ownership.
- **`batch = batch[:0]` with a `sync.Pool`.** Same aliasing, plus a pool that can never reclaim anything, since consumers keep the batches.
- **Sending `batch[:len(batch):len(batch)]`** (a full-slice expression). It stops the *consumer's* `append` from clobbering the producer, but the producer still overwrites the elements — the wrong direction of the same problem.
- **Allocating per document** (`out <- []Doc{d}`) to sidestep the aliasing. Correct contents, wrong batching, and the allocation budget rejects it.
- **Assuming `-race` will catch it.** With the consumer reading after the producer has exited there may be no concurrent access at all — the data is simply wrong. Aliasing bugs and data races overlap, but neither implies the other.
- **Reusing the array only for "the last partial batch".** Special cases in ownership rules are how the bug comes back six months later.
