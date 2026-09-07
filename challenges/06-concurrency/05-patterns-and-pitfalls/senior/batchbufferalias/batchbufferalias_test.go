package batchbufferalias

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func index(seq int, batch []string) string {
	return strconv.Itoa(seq) + ":" + strings.Join(batch, "+")
}

func TestIndexDocuments(t *testing.T) {
	cases := []struct {
		name    string
		docs    []string
		size    int
		workers int
		want    []string
	}{
		{"short_final_batch", []string{"a", "b", "c"}, 2, 2, []string{"0:a+b", "1:c"}},
		{"size_above_count", []string{"a"}, 5, 2, []string{"0:a"}},
		{"one_per_batch", []string{"a", "b", "c"}, 1, 2, []string{"0:a", "1:b", "2:c"}},
		{"size_floored", []string{"a", "b"}, 0, 2, []string{"0:a", "1:b"}},
		{"no_documents", nil, 3, 2, []string{}},
		{"single_worker_exact_multiple", []string{"a", "b", "c", "d"}, 2, 1, []string{"0:a+b", "1:c+d"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := IndexDocuments(tc.docs, tc.size, tc.workers, index)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("IndexDocuments() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestIndexDocumentsBatchesAreIndependent hands every batch to a pool that is
// still holding it while the batcher builds the next one. A shared buffer
// shows up both as wrong content and as a data race under -race.
func TestIndexDocumentsBatchesAreIndependent(t *testing.T) {
	const n, size = 600, 4

	docs := make([]string, n)
	for i := range docs {
		docs[i] = "d" + strconv.Itoa(i)
	}

	wantBatches := n / size
	want := make([]string, wantBatches)
	for b := 0; b < wantBatches; b++ {
		parts := make([]string, size)
		for i := 0; i < size; i++ {
			parts[i] = docs[b*size+i]
		}
		want[b] = strconv.Itoa(b) + ":" + strings.Join(parts, "+")
	}

	got := IndexDocuments(docs, size, 4, index)
	if !reflect.DeepEqual(got, want) {
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("batch %d summarised as %q, want %q — batches are sharing one backing array",
					i, got[i], want[i])
			}
		}
		t.Fatalf("got %d summaries, want %d", len(got), len(want))
	}
}
