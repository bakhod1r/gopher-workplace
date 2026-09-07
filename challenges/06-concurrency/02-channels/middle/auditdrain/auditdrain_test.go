package auditdrain

import (
	"reflect"
	"testing"
)

func buffered(events ...string) chan string {
	ch := make(chan string, len(events)+1)
	for _, e := range events {
		ch <- e
	}
	return ch
}

func TestDrainAuditLog(t *testing.T) {
	cases := []struct {
		name       string
		events     []string
		closeEvent bool
		stopped    bool
		want       []string
	}{
		{"stream_ends_normally", []string{"login", "grant", "revoke"}, true, false, []string{"login", "grant", "revoke"}},
		{"shutdown_drains_backlog", []string{"login", "grant"}, false, true, []string{"login", "grant"}},
		{"shutdown_with_empty_queue", nil, false, true, nil},
		{"closed_and_empty", nil, true, false, nil},
		{"single_event_then_close", []string{"login"}, true, false, []string{"login"}},
		{"shutdown_wins_over_open_stream", []string{"a", "b", "c"}, false, true, []string{"a", "b", "c"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ch := buffered(tc.events...)
			if tc.closeEvent {
				close(ch)
			}
			stop := make(chan struct{})
			if tc.stopped {
				close(stop)
			}

			got := DrainAuditLog(ch, stop)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("DrainAuditLog = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestStopUnblocksAWaitingDrain(t *testing.T) {
	events := make(chan string)
	stop := make(chan struct{})
	done := make(chan []string, 1)

	go func() { done <- DrainAuditLog(events, stop) }()

	events <- "login" // proves the drain is already receiving
	close(stop)

	got := <-done
	if len(got) != 1 || got[0] != "login" {
		t.Errorf("DrainAuditLog = %v, want [login]", got)
	}
}

func TestClosedStreamEndsDrainWithoutStop(t *testing.T) {
	events := make(chan string)
	stop := make(chan struct{}) // never closed
	done := make(chan []string, 1)

	go func() { done <- DrainAuditLog(events, stop) }()

	events <- "grant"
	close(events)

	got := <-done
	if !reflect.DeepEqual(got, []string{"grant"}) {
		t.Errorf("DrainAuditLog = %v, want [grant]", got)
	}
}
