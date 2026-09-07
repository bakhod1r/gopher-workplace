package orderbridge

import (
	"reflect"
	"strconv"
	"testing"
)

func label(o string) string { return "lbl:" + o }

func closedDone() chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

func TestShipManifests(t *testing.T) {
	open := make(chan struct{})
	defer close(open)

	cases := []struct {
		name    string
		done    <-chan struct{}
		batches [][]string
		want    []string
	}{
		{"two_batches", open, [][]string{{"o1", "o2"}, {"o3"}},
			[]string{"lbl:o1", "lbl:o2", "lbl:o3"}},
		{"empty_batch_skipped", open, [][]string{nil, {"o1"}, {}},
			[]string{"lbl:o1"}},
		{"single_batch", open, [][]string{{"a", "b", "c"}},
			[]string{"lbl:a", "lbl:b", "lbl:c"}},
		{"batch_order_kept", open, [][]string{{"z"}, {"a"}, {"m"}},
			[]string{"lbl:z", "lbl:a", "lbl:m"}},
		{"no_batches", open, nil, []string{}},
		{"depot_closed", closedDone(), [][]string{{"o1"}, {"o2"}}, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ShipManifests(tc.done, tc.batches, label)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ShipManifests() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestShipManifestsFlattensLargeRun(t *testing.T) {
	const nBatches, perBatch = 40, 25

	batches := make([][]string, nBatches)
	want := make([]string, 0, nBatches*perBatch)
	for b := range batches {
		batch := make([]string, perBatch)
		for i := range batch {
			batch[i] = "o" + strconv.Itoa(b) + "-" + strconv.Itoa(i)
			want = append(want, label(batch[i]))
		}
		batches[b] = batch
	}

	open := make(chan struct{})
	defer close(open)

	got := ShipManifests(open, batches, label)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ShipManifests() flattened %d labels, want %d in batch order", len(got), len(want))
	}
}
