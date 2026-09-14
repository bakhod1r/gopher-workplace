package relaydropsvalues

import (
	"reflect"
	"strconv"
	"testing"
	"time"
)

func tag(e string) string { return "t:" + e }

// relay runs RelayEvents with a bound so a wedged pipeline fails the test
// instead of hanging until the timeout kills the binary.
func relay(t *testing.T, events []string) []string {
	t.Helper()

	var got []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		got = RelayEvents(events, tag)
	}()

	select {
	case <-done:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("RelayEvents did not return within 5s")
		return nil
	}
}

func TestRelayEvents(t *testing.T) {
	cases := []struct {
		name   string
		events []string
		want   []string
	}{
		{"two_events", []string{"a", "b"}, []string{"t:a", "t:b"}},
		{"single_event", []string{"a"}, []string{"t:a"}},
		{"order_preserved", []string{"z", "a", "m"}, []string{"t:z", "t:a", "t:m"}},
		{"no_events", nil, []string{}},
		{"repeated_events", []string{"a", "a", "a"}, []string{"t:a", "t:a", "t:a"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := relay(t, tc.events)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RelayEvents(%v) = %v, want %v", tc.events, got, tc.want)
			}
		})
	}
}

// TestRelayEventsLosesNothing is the load case: a relay that gives up on a
// send whenever the sink is momentarily busy drops a large share of a real
// stream.
func TestRelayEventsLosesNothing(t *testing.T) {
	const n = 5000

	events := make([]string, n)
	want := make([]string, n)
	for i := range events {
		events[i] = "e" + strconv.Itoa(i)
		want[i] = tag(events[i])
	}

	got := relay(t, events)
	if len(got) != n {
		t.Fatalf("relayed %d events, want %d — the relay drops an event whenever the sink is not already waiting", len(got), n)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("relayed events do not match the source stream")
	}
}
