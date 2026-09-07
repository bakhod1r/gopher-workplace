package deviceheartbeat

import (
	"testing"
	"time"
)

func TestAwaitHeartbeat(t *testing.T) {
	cases := []struct {
		name    string
		beat    string
		hasBeat bool
		closed  bool
		within  time.Duration
		wantID  string
		wantOK  bool
	}{
		{"beat_available", "dev-7", true, false, time.Second, "dev-7", true},
		{"deadline_passes", "", false, false, 20 * time.Millisecond, "", false},
		{"stream_closed", "", false, true, time.Second, "", false},
		{"zero_budget_with_beat", "dev-1", true, false, 0, "dev-1", true},
		{"zero_budget_without_beat", "", false, false, 0, "", false},
		{"negative_budget_without_beat", "", false, false, -time.Second, "", false},
		{"closed_stream_zero_budget", "", false, true, 0, "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ch := make(chan string, 1)
			if tc.hasBeat {
				ch <- tc.beat
			}
			if tc.closed {
				close(ch)
			}

			id, ok := AwaitHeartbeat(ch, tc.within)
			if id != tc.wantID || ok != tc.wantOK {
				t.Errorf("AwaitHeartbeat = (%q, %v), want (%q, %v)", id, ok, tc.wantID, tc.wantOK)
			}
		})
	}
}

func TestReturnsBeforeTheDeadlineWhenABeatArrives(t *testing.T) {
	beats := make(chan string)
	type result struct {
		id string
		ok bool
	}
	done := make(chan result, 1)

	go func() {
		id, ok := AwaitHeartbeat(beats, 10*time.Second)
		done <- result{id, ok}
	}()

	beats <- "dev-42" // the receive proves AwaitHeartbeat is already waiting

	start := time.Now()
	got := <-done
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("returned after %v, want promptly after the beat", elapsed)
	}
	if got.id != "dev-42" || !got.ok {
		t.Errorf("AwaitHeartbeat = (%q, %v), want (dev-42, true)", got.id, got.ok)
	}
}

func TestDeadlineActuallyElapses(t *testing.T) {
	start := time.Now()
	if _, ok := AwaitHeartbeat(make(chan string), 50*time.Millisecond); ok {
		t.Fatal("ok = true, want false on timeout")
	}
	if elapsed := time.Since(start); elapsed < 40*time.Millisecond {
		t.Errorf("returned after %v, want it to wait out the 50ms budget", elapsed)
	}
}
