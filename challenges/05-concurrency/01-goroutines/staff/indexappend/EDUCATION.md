# Index Append

## Intuition

`append` looks like a single operation because it is one call, but on a shared slice it is a read-modify-write of three-word state: read the header, write the element at `len`, write back the header with `len+1`. Two goroutines that read the same `len` both write the same slot, and the second header write erases the first entry — the document is gone from the index with no error anywhere.

When the append crosses `cap` it is worse than a lost entry: the growing worker allocates a new array, copies the old contents, and repoints the header. Everything another worker wrote into the *old* array in the meantime is lost wholesale, which is why the missing count varies so wildly between runs.

The fix at staff level is not "put a mutex around it" — that serialises the collection step of every match. Give each worker its own slice, which is shared with nobody, and join them after `Wait`.

## Approach

1. Each goroutine appends into a local slice declared inside it — no sharing, no locking.
2. Publish that local slice into a per-worker slot of a pre-sized outer slice, indexed by worker.
3. After `Wait`, concatenate the parts in order.
4. Here the whole change must live inside the marked region, so the smallest correct in-place fix is a mutex around the shared append; the per-worker version is shown as the alternative below.

## Solution

```go
// Package indexappend — Gopher Workplace challenge.
package indexappend

import "sync"

// Match is one search hit.
type Match struct {
	Doc  string
	Rank int
}

// IndexDocuments scores every document across workers goroutines and returns
// every document that scored above the threshold. All matches must survive:
// the search index is rebuilt from this slice, and a dropped entry is a
// document that has silently disappeared from search.
//
// Examples:
//
//	IndexDocuments([]string{"aa", "b"}, 1, 2, rank) => 1 match
//	IndexDocuments(nil, 4, 0, rank)                 => []
//	IndexDocuments(docs, 0, 0, rank)                => []
func IndexDocuments(docs []string, workers, threshold int, rank func(string) int) []Match {
	if len(docs) == 0 || workers <= 0 {
		return nil
	}

	matches := make([]Match, 0, len(docs))
	var mu sync.Mutex
	var wg sync.WaitGroup

	chunk := (len(docs) + workers - 1) / workers
	for start := 0; start < len(docs); start += chunk {
		end := start + chunk
		if end > len(docs) {
			end = len(docs)
		}

		wg.Add(1)
		go func(part []string) {
			defer wg.Done()
			local := make([]Match, 0, len(part))
			for _, doc := range part {
				score := rank(doc)
				if score < threshold {
					continue
				}
				local = append(local, Match{Doc: doc, Rank: score})
			}
			mu.Lock()
			matches = append(matches, local...)
			mu.Unlock()
		}(docs[start:end])
	}

	wg.Wait()
	return matches
}
```

## Walkthrough

- `single_worker` indexes 500 documents correctly with the bug in place: one goroutine appending to its own slice is ordinary sequential code.
- `TestIndexDocumentsUnderLoad` rebuilds 200,000 documents with up to 32 workers. Under `-race` the detector reports concurrent writes to the slice header and to the backing array; without it, the match count comes back short by a different amount every run.
- The fix keeps the fast path lock-free: each worker fills a local slice with no synchronisation whatsoever, and takes the mutex exactly once, to splice its whole batch in. That is `workers` lock acquisitions instead of one per match.
- The result order is no longer input order — it is per-worker batches in whatever order the workers finish. The test compares the match *set*, because the contract is "every document exactly once", not "in this order".

## Pitfalls

- Locking around the per-match `append`: correct, and it turns the parallel collection into a serial one with 200,000 lock round trips.
- Pre-sizing with `make([]Match, 0, len(docs))` and assuming the capacity makes concurrent `append` safe. Capacity prevents reallocation, not the two workers writing the same slot at the same `len`.
- Writing to `matches[i]` by document index instead — that is race-free and keeps input order, but leaves zero-valued holes for the documents below the threshold, which have to be filtered afterwards.
- Using a channel per match and collecting centrally: correct, and a channel operation per match is far more expensive than a batched lock.
- Relying on the result order. Once the collection is batched per worker, the order is an implementation detail; sort it if you need one.
