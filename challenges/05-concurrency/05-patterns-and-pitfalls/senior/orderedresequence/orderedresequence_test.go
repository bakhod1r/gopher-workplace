package orderedresequence

import (
	"reflect"
	"strconv"
	"testing"
)

func enrich(event string) string { return event + "+geo" }

func deliver(record string) string { return "out:" + record }

func TestEnrichStream(t *testing.T) {
	cases := []struct {
		name    string
		events  []string
		workers int
		want    []string
	}{
		{"two_events", []string{"a", "b"}, 4, []string{"out:a+geo", "out:b+geo"}},
		{"single_event", []string{"a"}, 4, []string{"out:a+geo"}},
		{"single_worker", []string{"p", "q"}, 1, []string{"out:p+geo", "out:q+geo"}},
		{"worker_count_floored", []string{"solo"}, 0, []string{"out:solo+geo"}},
		{"no_events", nil, 4, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EnrichStream(tc.events, tc.workers, enrich, deliver)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("EnrichStream() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestEnrichStreamDeliversInStreamOrder is the load case: nine workers finish
// out of order, and the warehouse loader downstream requires stream order.
func TestEnrichStreamDeliversInStreamOrder(t *testing.T) {
	const n = 900

	events := make([]string, n)
	want := make([]string, n)
	for i := range events {
		events[i] = "ev-" + strconv.Itoa(i)
		want[i] = deliver(enrich(events[i]))
	}

	// deliver is documented to run on one goroutine, so an unguarded slice
	// here is safe — and -race proves the claim.
	var delivered []string

	got := EnrichStream(events, 9, enrich, func(record string) string {
		delivered = append(delivered, record)
		return deliver(record)
	})

	if len(got) != n {
		t.Fatalf("got %d records, want %d", len(got), n)
	}
	if !reflect.DeepEqual(got, want) {
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("record %d = %q, want %q — the pool's completion order was published as-is", i, got[i], want[i])
			}
		}
	}
	for i := range delivered {
		if delivered[i] != enrich(events[i]) {
			t.Fatalf("deliver call %d received %q, want %q — downstream must see stream order", i, delivered[i], enrich(events[i]))
		}
	}
}
