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
			// CHANGE CODE BELOW THIS LINE
			buf = buf[:0]
			// CHANGE CODE ABOVE THIS LINE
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
