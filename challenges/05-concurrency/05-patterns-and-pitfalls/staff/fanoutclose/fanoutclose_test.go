package fanoutclose

import (
	"testing"
)

const (
	docCount    = 100_000
	workerCount = 8
)

func score(doc int) int { return doc * 2 }

func collect(t *testing.T, ch <-chan int) (int, int) {
	t.Helper()
	count, sum := 0, 0
	for s := range ch {
		count++
		sum += s
	}
	return count, sum
}

func TestScoreDocuments(t *testing.T) {
	cases := []struct {
		name    string
		docs    int
		workers int
	}{
		{"single_doc", 1, 4},
		{"no_docs", 0, 4},
		{"one_worker", 1_000, 1},
		{"workers_below_one", 100, 0},
		{"more_workers_than_docs", 3, 32},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			count, sum := collect(t, ScoreDocuments(tc.docs, tc.workers, score))

			if count != tc.docs {
				t.Fatalf("received %d scores, want %d", count, tc.docs)
			}
			want := 0
			for doc := 0; doc < tc.docs; doc++ {
				want += score(doc)
			}
			if sum != want {
				t.Errorf("score checksum = %d, want %d", sum, want)
			}
		})
	}
}

// TestScoreDocumentsAtScale is the load case: with 100_000 documents the
// producers are still working long after the fan-out function has returned.
func TestScoreDocumentsAtScale(t *testing.T) {
	count, sum := collect(t, ScoreDocuments(docCount, workerCount, score))

	if count != docCount {
		t.Fatalf("received %d scores, want %d", count, docCount)
	}
	want := 0
	for doc := 0; doc < docCount; doc++ {
		want += score(doc)
	}
	if sum != want {
		t.Errorf("score checksum = %d, want %d", sum, want)
	}
}
