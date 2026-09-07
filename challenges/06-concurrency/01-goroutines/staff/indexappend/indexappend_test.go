package indexappend

import (
	"fmt"
	"slices"
	"testing"
)

func rank(doc string) int { return len(doc) }

func docs(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("doc-%07d", i)
	}
	return out
}

func check(t *testing.T, got []Match, in []string, threshold int) {
	t.Helper()
	want := make([]string, 0, len(in))
	for _, doc := range in {
		if rank(doc) >= threshold {
			want = append(want, doc)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("collected %d matches, want %d — %d were lost", len(got), len(want), len(want)-len(got))
	}
	names := make([]string, len(got))
	for i, m := range got {
		names[i] = m.Doc
		if m.Rank != rank(m.Doc) {
			t.Fatalf("match %d has rank %d, want %d", i, m.Rank, rank(m.Doc))
		}
	}
	slices.Sort(names)
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Fatalf("the collected match set does not equal the expected set")
	}
}

func TestIndexDocuments(t *testing.T) {
	cases := []struct {
		name      string
		docs      []string
		workers   int
		threshold int
	}{
		{"empty", nil, 4, 0},
		{"no_workers", docs(8), 0, 0},
		{"single_worker", docs(500), 1, 0},
		{"threshold_filters_all", docs(64), 4, 100},
		{"single_doc", docs(1), 4, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := IndexDocuments(tc.docs, tc.workers, tc.threshold, rank)
			if tc.workers <= 0 || len(tc.docs) == 0 {
				if got != nil {
					t.Fatalf("IndexDocuments() = %v, want nil", got)
				}
				return
			}
			check(t, got, tc.docs, tc.threshold)
		})
	}
}

// TestIndexDocumentsUnderLoad is the graded constraint: every document above the
// threshold must appear exactly once in a 200,000-document rebuild. append is a
// read-modify-write of a slice header shared by every worker.
func TestIndexDocumentsUnderLoad(t *testing.T) {
	const n = 200_000
	in := docs(n)

	for _, workers := range []int{2, 8, 32} {
		check(t, IndexDocuments(in, workers, 0, rank), in, 0)
	}
}
