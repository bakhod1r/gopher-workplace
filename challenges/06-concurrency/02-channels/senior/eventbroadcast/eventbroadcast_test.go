package eventbroadcast

import (
	"reflect"
	"testing"
)

// broadcast runs Broadcast with roomy inboxes and reports a panic as a test
// failure instead of tearing the binary down.
func broadcast(t *testing.T, events []string, subscribers int) [][]string {
	t.Helper()

	inboxes := make([]chan string, subscribers)
	for i := range inboxes {
		inboxes[i] = make(chan string, len(events)+1)
	}

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("Broadcast panicked: %v", r)
			}
		}()
		Broadcast(events, inboxes)
	}()

	got := make([][]string, subscribers)
	for i, inbox := range inboxes {
		for e := range inbox {
			got[i] = append(got[i], e)
		}
	}
	return got
}

func TestBroadcast(t *testing.T) {
	cases := []struct {
		name        string
		events      []string
		subscribers int
		want        []string
	}{
		{"two_events_two_subscribers", []string{"e1", "e2"}, 2, []string{"e1", "e2"}},
		{"single_event", []string{"e1"}, 1, []string{"e1"}},
		{"no_events", nil, 2, nil},
		{"three_subscribers", []string{"e1", "e2", "e3"}, 3, []string{"e1", "e2", "e3"}},
		{"single_subscriber_many_events", []string{"a", "b", "c", "d"}, 1, []string{"a", "b", "c", "d"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := broadcast(t, tc.events, tc.subscribers)
			for i, inbox := range got {
				if !reflect.DeepEqual(inbox, tc.want) {
					t.Errorf("inbox %d = %v, want %v", i, inbox, tc.want)
				}
			}
		})
	}
}

func TestEveryInboxIsClosedExactlyOnce(t *testing.T) {
	inboxes := []chan string{make(chan string, 4), make(chan string, 4)}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Broadcast panicked: %v", r)
		}
	}()
	Broadcast([]string{"e1", "e2"}, inboxes)

	for i, inbox := range inboxes {
		for range inbox {
		}
		if _, open := <-inbox; open {
			t.Errorf("inbox %d was not closed", i)
		}
	}
}

func TestSubscribersRangeToCompletion(t *testing.T) {
	inboxes := []chan string{make(chan string, 8)}
	done := make(chan []string, 1)

	go func() {
		var got []string
		for e := range inboxes[0] {
			got = append(got, e)
		}
		done <- got
	}()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Broadcast panicked: %v", r)
		}
	}()
	Broadcast([]string{"e1", "e2", "e3"}, inboxes)

	if got := <-done; !reflect.DeepEqual(got, []string{"e1", "e2", "e3"}) {
		t.Errorf("subscriber saw %v, want [e1 e2 e3]", got)
	}
}
