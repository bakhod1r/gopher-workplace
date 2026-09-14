package idlewatchdog

import (
	"reflect"
	"testing"
	"time"
)

func loaded(jobs ...string) chan string {
	ch := make(chan string, len(jobs)+1)
	for _, j := range jobs {
		ch <- j
	}
	return ch
}

func TestWatchQueue(t *testing.T) {
	cases := []struct {
		name         string
		jobs         []string
		closeQueue   bool
		idle         time.Duration
		want         []string
		wantTimedOut bool
	}{
		{"closed_queue", []string{"a", "b"}, true, time.Second, []string{"a", "b"}, false},
		{"silent_queue_times_out", nil, false, 50 * time.Millisecond, nil, true},
		{"backlog_then_silence", []string{"a", "b"}, false, 50 * time.Millisecond, []string{"a", "b"}, true},
		{"watchdog_disabled", []string{"a", "b"}, true, 0, []string{"a", "b"}, false},
		{"negative_idle_disables", []string{"a"}, true, -time.Second, []string{"a"}, false},
		{"closed_and_empty", nil, true, time.Second, nil, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ch := loaded(tc.jobs...)
			if tc.closeQueue {
				close(ch)
			}

			got, timedOut := WatchQueue(ch, tc.idle)
			if !reflect.DeepEqual(got, tc.want) || timedOut != tc.wantTimedOut {
				t.Errorf("WatchQueue = (%v, %v), want (%v, %v)", got, timedOut, tc.want, tc.wantTimedOut)
			}
		})
	}
}

func TestBudgetRestartsAfterEveryJob(t *testing.T) {
	jobs := make(chan string)
	type result struct {
		processed []string
		timedOut  bool
	}
	done := make(chan result, 1)

	const idle = 80 * time.Millisecond
	go func() {
		p, to := WatchQueue(jobs, idle)
		done <- result{p, to}
	}()

	start := time.Now()
	for i := 0; i < 5; i++ {
		jobs <- "job" // each send lands well inside the budget
	}
	close(jobs)

	got := <-done
	if got.timedOut {
		t.Error("timedOut = true, want false: the budget must restart after every job")
	}
	if len(got.processed) != 5 {
		t.Errorf("processed %d jobs, want 5", len(got.processed))
	}
	if elapsed := time.Since(start); elapsed > 10*idle {
		t.Errorf("took %v, far longer than the work required", elapsed)
	}
}

func TestDisabledWatchdogWaitsForTheClose(t *testing.T) {
	jobs := make(chan string)
	done := make(chan []string, 1)

	go func() {
		p, timedOut := WatchQueue(jobs, 0)
		if timedOut {
			t.Error("timedOut = true, want false when the watchdog is disabled")
		}
		done <- p
	}()

	time.AfterFunc(60*time.Millisecond, func() {
		jobs <- "late"
		close(jobs)
	})

	if got := <-done; !reflect.DeepEqual(got, []string{"late"}) {
		t.Errorf("processed = %v, want [late]", got)
	}
}
