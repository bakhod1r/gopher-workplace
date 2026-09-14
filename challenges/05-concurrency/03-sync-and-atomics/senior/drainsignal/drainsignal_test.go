package drainsignal

import (
	"runtime"
	"testing"
	"time"
)

// await spins until cond holds, failing the test instead of hanging forever.
func await(t *testing.T, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestInflight(t *testing.T) {
	cases := []struct {
		name  string
		begin int
		done  int
		want  int
	}{
		{"nothing_in_flight", 0, 0, 0},
		{"one_request", 1, 0, 1},
		{"request_completed", 1, 1, 0},
		{"partial_drain", 3, 1, 2},
		{"full_drain", 4, 4, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := NewDrain()
			for i := 0; i < tc.begin; i++ {
				d.Begin()
			}
			for i := 0; i < tc.done; i++ {
				d.Done()
			}
			if got := d.Inflight(); got != tc.want {
				t.Fatalf("Inflight() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestWaitReturnsWhenAlreadyDrained(t *testing.T) {
	d := NewDrain()
	done := make(chan struct{})
	go func() { d.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Wait blocked on an already-drained drain")
	}
}

// TestEverySubsystemIsReleased is the regression test: the server, the metrics
// flusher and the supervisor all wait for the drain, and all of them must be
// released when the last request finishes.
func TestEverySubsystemIsReleased(t *testing.T) {
	const subsystems = 4
	d := NewDrain()
	d.Begin()
	d.Begin()

	released := make(chan struct{}, subsystems)
	for i := 0; i < subsystems; i++ {
		go func() { d.Wait(); released <- struct{}{} }()
	}
	await(t, func() bool { return d.Waiting() == subsystems }, "every subsystem to wait on the drain")

	d.Done()
	if got := d.Inflight(); got != 1 {
		t.Fatalf("Inflight() = %d, want 1", got)
	}
	d.Done()

	for i := 0; i < subsystems; i++ {
		select {
		case <-released:
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of %d subsystems were released; %d still waiting on the drain",
				i, subsystems, d.Waiting())
		}
	}
	if got := d.Waiting(); got != 0 {
		t.Errorf("Waiting() = %d, want 0", got)
	}
}
