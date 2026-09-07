package webhookspill

import (
	"reflect"
	"strconv"
	"testing"
	"time"
)

func deliveries(n int) []Delivery {
	out := make([]Delivery, n)
	for i := range out {
		out[i] = Delivery{ID: "d" + strconv.Itoa(i+1), Endpoint: "https://example.test/hook"}
	}
	return out
}

func ids(prefix string, from, to int) []string {
	var out []string
	for i := from; i <= to; i++ {
		out = append(out, prefix+strconv.Itoa(i))
	}
	return out
}

// enqueue calls EnqueueDeliveries with a bounded wait, so a handler that
// blocks on a full queue fails the test instead of hanging the suite.
func enqueue(t *testing.T, capacity int, ds []Delivery) (accepted, spilled []string) {
	t.Helper()

	type result struct{ accepted, spilled []string }
	done := make(chan result, 1)

	go func() {
		a, s := EnqueueDeliveries(make(chan Delivery, capacity), ds)
		done <- result{a, s}
	}()

	select {
	case r := <-done:
		return r.accepted, r.spilled
	case <-time.After(3 * time.Second):
		t.Fatal("EnqueueDeliveries never returned: the handler blocked on a full queue")
		return nil, nil
	}
}

func TestEnqueueDeliveries(t *testing.T) {
	cases := []struct {
		name         string
		capacity     int
		count        int
		wantAccepted []string
		wantSpilled  []string
	}{
		{"queue_fills_up", 2, 3, ids("d", 1, 2), ids("d", 3, 3)},
		{"room_to_spare", 5, 1, ids("d", 1, 1), nil},
		{"unbuffered_queue_spills", 0, 1, nil, ids("d", 1, 1)},
		{"exact_fit", 3, 3, ids("d", 1, 3), nil},
		{"no_deliveries", 2, 0, nil, nil},
		{"heavy_burst", 1, 5, ids("d", 1, 1), ids("d", 2, 5)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			accepted, spilled := enqueue(t, tc.capacity, deliveries(tc.count))
			if !reflect.DeepEqual(accepted, tc.wantAccepted) {
				t.Errorf("accepted = %v, want %v", accepted, tc.wantAccepted)
			}
			if !reflect.DeepEqual(spilled, tc.wantSpilled) {
				t.Errorf("spilled = %v, want %v", spilled, tc.wantSpilled)
			}
		})
	}
}

func TestEveryDeliveryIsAccountedFor(t *testing.T) {
	accepted, spilled := enqueue(t, 4, deliveries(50))
	if len(accepted) != 4 {
		t.Errorf("accepted %d, want 4", len(accepted))
	}
	if len(accepted)+len(spilled) != 50 {
		t.Errorf("accepted %d + spilled %d, want 50", len(accepted), len(spilled))
	}
}

func TestQueuedDeliveriesReachTheWorkers(t *testing.T) {
	queue := make(chan Delivery, 2)
	done := make(chan []string, 1)

	go func() {
		a, _ := EnqueueDeliveries(queue, deliveries(3))
		done <- a
	}()

	select {
	case accepted := <-done:
		if !reflect.DeepEqual(accepted, []string{"d1", "d2"}) {
			t.Fatalf("accepted = %v, want [d1 d2]", accepted)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("EnqueueDeliveries never returned")
	}

	if got := <-queue; got.ID != "d1" {
		t.Errorf("first queued delivery = %q, want d1", got.ID)
	}
}
