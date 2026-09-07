package deadletterdrain

import (
	"reflect"
	"testing"
	"time"
)

func queued(messages ...string) chan string {
	ch := make(chan string, len(messages)+2)
	for _, m := range messages {
		ch <- m
	}
	return ch
}

// drain calls DrainDeadLetters with a bounded wait, so a drain that blocks on
// an empty open queue fails the test instead of hanging the suite.
func drain(t *testing.T, queue <-chan string, stop <-chan struct{}) []string {
	t.Helper()

	done := make(chan []string, 1)
	go func() { done <- DrainDeadLetters(queue, stop) }()

	select {
	case got := <-done:
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("DrainDeadLetters never returned: the shutdown drain blocked on an empty queue")
		return nil
	}
}

func closedStop() <-chan struct{} {
	stop := make(chan struct{})
	close(stop)
	return stop
}

func TestDrainDeadLetters(t *testing.T) {
	cases := []struct {
		name       string
		messages   []string
		closeQueue bool
		stopped    bool
		want       []string
	}{
		{"queue_closed_normally", []string{"m1", "m2"}, true, false, []string{"m1", "m2"}},
		{"shutdown_drains_backlog", []string{"m1", "m2"}, false, true, []string{"m1", "m2"}},
		{"shutdown_with_empty_queue", nil, false, true, nil},
		{"closed_and_empty", nil, true, false, nil},
		{"single_message", []string{"m1"}, false, true, []string{"m1"}},
		{"large_backlog", []string{"a", "b", "c", "d", "e"}, false, true, []string{"a", "b", "c", "d", "e"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := queued(tc.messages...)
			if tc.closeQueue {
				close(q)
			}
			stop := make(chan struct{})
			if tc.stopped {
				close(stop)
			}

			got := drain(t, q, stop)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("DrainDeadLetters = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestStopWhileWaitingReturnsPromptly(t *testing.T) {
	queue := make(chan string)
	stop := make(chan struct{})
	done := make(chan []string, 1)

	go func() { done <- DrainDeadLetters(queue, stop) }()

	queue <- "m1" // proves the drain is already receiving
	close(stop)

	select {
	case got := <-done:
		if !reflect.DeepEqual(got, []string{"m1"}) {
			t.Errorf("DrainDeadLetters = %v, want [m1]", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("DrainDeadLetters did not return after stop")
	}
}

func TestNothingIsLostOnShutdown(t *testing.T) {
	q := queued("m1", "m2", "m3")
	got := drain(t, q, closedStop())
	if len(got) != 3 {
		t.Errorf("DrainDeadLetters = %v, want all three messages", got)
	}
}
