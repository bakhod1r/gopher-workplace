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
			for _, doc := range part {
				score := rank(doc)
				if score < threshold {
					continue
				}
				// CHANGE CODE BELOW THIS LINE
				matches = append(matches, Match{Doc: doc, Rank: score})
				// CHANGE CODE ABOVE THIS LINE
			}
		}(docs[start:end])
	}

	wg.Wait()
	return matches
}
