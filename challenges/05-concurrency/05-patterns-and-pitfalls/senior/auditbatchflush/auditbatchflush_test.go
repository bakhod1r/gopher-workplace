package auditbatchflush

import (
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func ship(seq int, batch []string) string {
	return strconv.Itoa(seq) + ":" + strings.Join(batch, "+")
}

func TestShipAuditEvents(t *testing.T) {
	cases := []struct {
		name    string
		events  []string
		size    int
		workers int
		want    []string
	}{
		{"exact_multiple", []string{"a", "b", "c", "d"}, 2, 2, []string{"0:a+b", "1:c+d"}},
		{"short_final_batch", []string{"a", "b", "c"}, 2, 2, []string{"0:a+b", "1:c"}},
		{"size_above_count", []string{"a", "b"}, 5, 2, []string{"0:a+b"}},
		{"one_per_batch", []string{"a", "b", "c"}, 1, 3, []string{"0:a", "1:b", "2:c"}},
		{"size_floored", []string{"a", "b"}, 0, 2, []string{"0:a", "1:b"}},
		{"single_worker", []string{"a", "b", "c"}, 2, 1, []string{"0:a+b", "1:c"}},
		{"no_events", nil, 3, 2, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ShipAuditEvents(tc.events, tc.size, tc.workers, ship)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ShipAuditEvents() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestShipAuditEventsKeepsEveryEvent(t *testing.T) {
	const n, size = 1001, 8

	events := make([]string, n)
	for i := range events {
		events[i] = "e" + strconv.Itoa(i)
	}

	var shipped atomic.Int64
	got := ShipAuditEvents(events, size, 5, func(seq int, batch []string) string {
		shipped.Add(int64(len(batch)))
		return ship(seq, batch)
	})

	wantBatches := (n + size - 1) / size
	if len(got) != wantBatches {
		t.Fatalf("got %d receipts, want %d", len(got), wantBatches)
	}
	if shipped.Load() != n {
		t.Fatalf("shipped %d events, want %d — the last, short batch was dropped", shipped.Load(), n)
	}
	if last := got[len(got)-1]; last != strconv.Itoa(wantBatches-1)+":e1000" {
		t.Errorf("final receipt = %q, want the one-event tail batch", last)
	}
}
