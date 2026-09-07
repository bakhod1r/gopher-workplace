package bridgeignoresok

import (
	"reflect"
	"strconv"
	"testing"
	"time"
)

func label(o string) string { return "lbl:" + o }

// ship runs ShipManifests with a bound so a bridge that never finishes fails
// the test instead of hanging until the timeout kills the binary.
func ship(t *testing.T, batches [][]string) []string {
	t.Helper()

	var got []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		got = ShipManifests(batches, label)
	}()

	select {
	case <-done:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("ShipManifests did not return within 5s: the bridge never noticed that the stream of batches ended")
		return nil
	}
}

func TestShipManifests(t *testing.T) {
	cases := []struct {
		name    string
		batches [][]string
		want    []string
	}{
		{"two_batches", [][]string{{"o1", "o2"}, {"o3"}}, []string{"lbl:o1", "lbl:o2", "lbl:o3"}},
		{"single_batch", [][]string{{"a", "b", "c"}}, []string{"lbl:a", "lbl:b", "lbl:c"}},
		{"empty_batch_skipped", [][]string{nil, {"o1"}, {}}, []string{"lbl:o1"}},
		{"batch_order_kept", [][]string{{"z"}, {"a"}, {"m"}}, []string{"lbl:z", "lbl:a", "lbl:m"}},
		{"no_batches", nil, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ship(t, tc.batches)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ShipManifests() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestShipManifestsFlattensLargeRun(t *testing.T) {
	const nBatches, perBatch = 30, 20

	batches := make([][]string, nBatches)
	var want []string
	for b := range batches {
		batch := make([]string, perBatch)
		for i := range batch {
			batch[i] = "o" + strconv.Itoa(b) + "-" + strconv.Itoa(i)
			want = append(want, label(batch[i]))
		}
		batches[b] = batch
	}

	got := ship(t, batches)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ShipManifests() flattened %d labels, want %d in batch order", len(got), len(want))
	}
}
