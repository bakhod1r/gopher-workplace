package rebalancewatch

import (
	"reflect"
	"testing"
	"time"
)

// drain ranges over the assignments with a bounded wait, so a channel that is
// never closed fails the test instead of hanging the suite.
func drain(t *testing.T, assignments <-chan string) []string {
	t.Helper()

	done := make(chan []string, 1)
	go func() {
		var got []string
		for a := range assignments {
			got = append(got, a)
		}
		done <- got
	}()

	select {
	case got := <-done:
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("ranging over the assignments never finished: the channel is not closed")
		return nil
	}
}

func TestWatchAssignments(t *testing.T) {
	cases := []struct {
		name    string
		notices []string
		revoke  string
		want    []string
	}{
		{"revoke_in_the_middle", []string{"p1", "revoke", "p2"}, "revoke", []string{"p1"}},
		{"no_revoke", []string{"p1", "p2"}, "revoke", []string{"p1", "p2"}},
		{"revoke_first", []string{"revoke", "p1"}, "revoke", nil},
		{"revoke_last", []string{"p1", "p2", "revoke"}, "revoke", []string{"p1", "p2"}},
		{"no_notices", nil, "revoke", nil},
		{"two_revokes", []string{"p1", "revoke", "revoke"}, "revoke", []string{"p1"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := drain(t, WatchAssignments(tc.notices, tc.revoke))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("assignments = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestChannelIsClosedAfterARevoke(t *testing.T) {
	assignments := WatchAssignments([]string{"p1", "revoke", "p2"}, "revoke")
	drain(t, assignments)

	select {
	case _, open := <-assignments:
		if open {
			t.Error("assignments channel was not closed")
		}
	case <-time.After(time.Second):
		t.Fatal("receiving from the drained channel blocked: it was never closed after the revoke")
	}
}

func TestConsumerRetiresOnRevoke(t *testing.T) {
	assignments := WatchAssignments([]string{"p1", "p2", "revoke"}, "revoke")
	retired := make(chan int, 1)

	go func() {
		count := 0
		for range assignments {
			count++
		}
		retired <- count
	}()

	select {
	case count := <-retired:
		if count != 2 {
			t.Errorf("consumer saw %d assignments, want 2", count)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the consumer never retired: the revoke path leaves the channel open")
	}
}
