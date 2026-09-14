package auditshipper

import (
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func ship(b AuditBatch) string {
	return strconv.Itoa(b.Seq) + ":" + strings.Join(b.Events, "+")
}

func closedDone() chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

func TestShipAuditLog(t *testing.T) {
	open := make(chan struct{})
	defer close(open)

	cases := []struct {
		name    string
		done    <-chan struct{}
		events  []string
		size    int
		workers int
		want    []string
	}{
		{"short_final_batch", open, []string{"a", "b", "c"}, 2, 2, []string{"0:a+b", "1:c"}},
		{"exact_multiple", open, []string{"a", "b", "c", "d"}, 2, 3, []string{"0:a+b", "1:c+d"}},
		{"size_above_count", open, []string{"a"}, 5, 2, []string{"0:a"}},
		{"one_event_per_batch", open, []string{"a", "b", "c"}, 1, 2, []string{"0:a", "1:b", "2:c"}},
		{"size_floored", open, []string{"a", "b"}, 0, 2, []string{"0:a", "1:b"}},
		{"single_shipper", open, []string{"a", "b", "c"}, 2, 1, []string{"0:a+b", "1:c"}},
		{"nothing_logged", open, nil, 3, 2, []string{}},
		{"sink_disconnected", closedDone(), []string{"a", "b"}, 2, 2, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ShipAuditLog(tc.done, tc.events, tc.size, tc.workers, ship)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ShipAuditLog() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestShipAuditLogKeepsEveryEvent(t *testing.T) {
	const n, size = 1001, 8

	events := make([]string, n)
	for i := range events {
		events[i] = "e" + strconv.Itoa(i)
	}

	open := make(chan struct{})
	defer close(open)

	var shipped atomic.Int64
	got := ShipAuditLog(open, events, size, 5, func(b AuditBatch) string {
		shipped.Add(int64(len(b.Events)))
		return ship(b)
	})

	wantBatches := (n + size - 1) / size
	if len(got) != wantBatches {
		t.Fatalf("got %d receipts, want %d", len(got), wantBatches)
	}
	if shipped.Load() != n {
		t.Errorf("shipped %d events, want %d — the short final batch must be flushed", shipped.Load(), n)
	}
	for i, receipt := range got {
		if !strings.HasPrefix(receipt, strconv.Itoa(i)+":") {
			t.Fatalf("receipt[%d] = %q, want batch sequence %d", i, receipt, i)
		}
	}
	if last := got[len(got)-1]; last != strconv.Itoa(wantBatches-1)+":e1000" {
		t.Errorf("final receipt = %q, want the one-event tail batch", last)
	}
}
