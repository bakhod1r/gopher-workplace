# Document Index Batcher

## Intuition

`buf = buf[:0]` is the standard trick for reusing a buffer, and it is exactly right when nobody else is looking at that buffer. Here the batch was just handed to a worker, and the worker holds a slice header pointing into the same array. The next `append` writes over document zero while the indexer is reading it.

The result is not a crash. It is batch 1 summarising the contents of batch 2, which looks like a plausible indexing bug anywhere except in the batcher.

## Approach

1. Allocate a fresh buffer for the next batch: `buf = make([]string, 0, size)`.
2. That gives every emitted batch its own backing array, so the handoff is a genuine transfer of ownership.
3. The final partial flush already sends `buf` and never touches it again, so it needs no change.

## Solution

```go
// Package batchbufferalias — Gopher Workplace challenge.
package batchbufferalias

import "sync"

// IndexDocuments groups documents into batches of at most size and hands each
// batch to a pool of indexer goroutines, returning one summary per batch in
// batch order.
//
// The batching stage owns the buffer it fills; once a batch has been handed to
// a worker, that worker reads it concurrently with the batcher building the
// next one.
//
// Examples:
//
//	IndexDocuments(["a" "b" "c"], 2, 2, index) => ["0:a+b" "1:c"]
//	IndexDocuments(["a"], 5, 2, index)         => ["0:a"]
//	IndexDocuments(nil, 2, 2, index)           => []
func IndexDocuments(docs []string, size, workers int, index func(seq int, batch []string) string) []string {
	if len(docs) == 0 {
		return []string{}
	}
	if size < 1 {
		size = 1
	}
	if workers < 1 {
		workers = 1
	}

	nBatches := (len(docs) + size - 1) / size
	out := make([]string, nBatches)

	type batch struct {
		seq  int
		docs []string
	}
	batches := make(chan batch)

	go func() {
		defer close(batches)

		seq := 0
		buf := make([]string, 0, size)
		for _, d := range docs {
			buf = append(buf, d)
			if len(buf) < size {
				continue
			}
			batches <- batch{seq: seq, docs: buf}
			seq++
			buf = make([]string, 0, size)
		}
		if len(buf) > 0 {
			batches <- batch{seq: seq, docs: buf}
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range batches {
				out[b.seq] = index(b.seq, b.docs)
			}
		}()
	}
	wg.Wait()

	return out
}
```

## Walkthrough

- `one_per_batch` and `size_above_count` pass either way: with one document per batch, or only one batch in total, there is no second `append` to overwrite anything.
- `short_final_batch` is the near miss — three documents, two batches, and the reuse usually happens after the first batch has already been summarised.
- `TestIndexDocumentsBatchesAreIndependent` pushes 600 documents through four workers. Now the batcher is always several batches ahead of somebody, and the summaries come back mixed: the assertion prints the first batch whose contents are wrong. `-race` independently reports the write-after-handoff.
- With a fresh `make` per batch, each worker owns its slice outright and the batcher can run as far ahead as it likes.

## Pitfalls

- `copy(dst, buf)` into a new slice: also correct, and more code than `make`.
- Reusing the buffer but sending `append([]string(nil), buf...)`: correct, and it hides the ownership rule behind a clever expression.
- Assuming the channel send "copies the data": it copies the slice *header* — three words — not the elements.
- Deciding it is safe because the worker is fast: the race detector disagrees, and so will production under load.
