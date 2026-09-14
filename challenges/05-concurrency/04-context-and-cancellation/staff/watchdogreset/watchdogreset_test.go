package watchdogreset

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestQuietConnectionIsKilled(t *testing.T) {
	w := NewWatchdog(context.Background(), 30*time.Millisecond)
	defer w.Stop()

	select {
	case <-w.Context().Done():
		if !errors.Is(w.Context().Err(), context.Canceled) {
			t.Fatalf("Err() = %v, want Canceled", w.Context().Err())
		}
	case <-time.After(waitLimit):
		t.Fatal("a connection that never heartbeated was not killed")
	}
}

// TestHeartbeatsKeepTheConnectionAlive is the discriminator: the peer is
// talking steadily, and the connection must survive well past the idle window.
func TestHeartbeatsKeepTheConnectionAlive(t *testing.T) {
	const idle = 40 * time.Millisecond

	w := NewWatchdog(context.Background(), idle)
	defer w.Stop()

	deadline := time.Now().Add(5 * idle)
	for time.Now().Before(deadline) {
		w.Heartbeat()
		time.Sleep(idle / 4)

		select {
		case <-w.Context().Done():
			t.Fatal("the connection was killed while the peer was still heartbeating — " +
				"the customer's stream is cut mid-line")
		default:
		}
	}
}

// TestSilenceAfterHeartbeatsStillKills keeps the watchdog useful: a peer that
// stops talking must still be detected.
func TestSilenceAfterHeartbeatsStillKills(t *testing.T) {
	const idle = 30 * time.Millisecond

	w := NewWatchdog(context.Background(), idle)
	defer w.Stop()

	for i := 0; i < 3; i++ {
		w.Heartbeat()
		time.Sleep(idle / 3)
	}

	select {
	case <-w.Context().Done():
	case <-time.After(waitLimit):
		t.Fatal("a peer that went quiet after heartbeating was never detected")
	}
}

// TestParentCancellationEndsTheWatchdog keeps the outer bound.
func TestParentCancellationEndsTheWatchdog(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())

	w := NewWatchdog(parent, time.Hour)
	defer w.Stop()

	cancel()

	select {
	case <-w.Context().Done():
	case <-time.After(waitLimit):
		t.Fatal("the watchdog outlived its parent")
	}
}

// TestManyConnectionsReleaseTheirTimers applies the pressure: a server holds
// thousands of streams, and stopping them must release everything.
func TestManyConnectionsReleaseTheirTimers(t *testing.T) {
	const conns = 2_000

	base := runtime.NumGoroutine()

	all := make([]*Watchdog, conns)
	for i := range all {
		all[i] = NewWatchdog(context.Background(), time.Hour)
		all[i].Heartbeat()
	}
	for _, w := range all {
		select {
		case <-w.Context().Done():
			t.Fatal("a heartbeating connection was killed")
		default:
		}
		w.Stop()
	}

	settle(t, "the watchdogs to be released",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
