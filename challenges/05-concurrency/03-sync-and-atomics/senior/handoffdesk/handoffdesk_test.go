package handoffdesk

import (
	"runtime"
	"sort"
	"testing"
	"time"
)

// await spins until cond holds, failing the test instead of hanging forever.
func await(t *testing.T, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestCollectAfterDrop(t *testing.T) {
	cases := []struct {
		name     string
		drops    []string
		collects int
		want     []string
		wantLen  int
	}{
		{"single_parcel", []string{"p-1"}, 1, []string{"p-1"}, 0},
		{"fifo_order", []string{"a", "b", "c"}, 3, []string{"a", "b", "c"}, 0},
		{"partial_collection", []string{"a", "b", "c"}, 2, []string{"a", "b"}, 1},
		{"one_of_two", []string{"x", "y"}, 1, []string{"x"}, 1},
		{"duplicate_labels", []string{"a", "a"}, 2, []string{"a", "a"}, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := NewDesk()
			for _, p := range tc.drops {
				d.Drop(p)
			}
			for i := 0; i < tc.collects; i++ {
				if got := d.Collect(); got != tc.want[i] {
					t.Fatalf("Collect() #%d = %q, want %q", i, got, tc.want[i])
				}
			}
			if got := d.Len(); got != tc.wantLen {
				t.Errorf("Len() = %d, want %d", got, tc.wantLen)
			}
		})
	}
}

// TestCollectorWaitsForParcel is the regression test: a fulfilment worker that
// arrives at an empty desk must park correctly and be handed the next parcel.
func TestCollectorWaitsForParcel(t *testing.T) {
	d := NewDesk()
	got := make(chan string, 1)
	go func() { got <- d.Collect() }()

	await(t, func() bool { return d.Waiting() == 1 }, "the collector to park at the desk")
	d.Drop("p-late")

	select {
	case parcel := <-got:
		if parcel != "p-late" {
			t.Fatalf("Collect() = %q, want p-late", parcel)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Collect did not return after a Drop")
	}
	if got := d.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}
}

// TestManyCollectorsManyParcels runs the real shape: a shift of workers parked
// at an empty desk, then a batch of parcels.
func TestManyCollectorsManyParcels(t *testing.T) {
	const n = 16
	d := NewDesk()

	got := make(chan string, n)
	for i := 0; i < n; i++ {
		go func() { got <- d.Collect() }()
	}
	await(t, func() bool { return d.Waiting() == n }, "all collectors to park")

	for i := 0; i < n; i++ {
		d.Drop(string(rune('a' + i)))
	}

	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		select {
		case p := <-got:
			out = append(out, p)
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of %d collectors were served", len(out), n)
		}
	}
	sort.Strings(out)
	for i := 0; i < n; i++ {
		if want := string(rune('a' + i)); out[i] != want {
			t.Fatalf("parcel %d = %q, want %q", i, out[i], want)
		}
	}
	if got := d.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}
}
