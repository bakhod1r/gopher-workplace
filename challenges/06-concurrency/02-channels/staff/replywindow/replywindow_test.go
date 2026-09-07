package replywindow

import (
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

// stopWithin tears the broker down, failing if the teardown is wedged.
func stopWithin(t *testing.T, b *Broker) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		b.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("Stop did not return — the worker is parked on a reply nobody will read")
	}
}

// askWithin runs one Ask under a hard bound so a wedged broker fails the test
// instead of hanging it.
func askWithin(t *testing.T, b *Broker, key int, timeout time.Duration) (int, bool) {
	t.Helper()
	type answer struct {
		v  int
		ok bool
	}
	done := make(chan answer, 1)
	go func() {
		v, ok := b.Ask(key, timeout)
		done <- answer{v, ok}
	}()
	select {
	case a := <-done:
		return a.v, a.ok
	case <-time.After(waitLimit):
		t.Fatalf("Ask(%d) never returned", key)
		return 0, false
	}
}

func TestAskAnswersAndTimesOut(t *testing.T) {
	b := NewBroker(time.Millisecond)
	defer stopWithin(t, b)

	if v, ok := askWithin(t, b, 21, time.Second); !ok || v != 42 {
		t.Fatalf("Ask(21) = (%d, %v), want (42, true)", v, ok)
	}
	if v, ok := askWithin(t, b, 0, time.Second); !ok || v != 0 {
		t.Fatalf("Ask(0) = (%d, %v), want (0, true)", v, ok)
	}
}

// TestAbandonedCallerDoesNotWedgeTheBroker is the discriminator: a caller times
// out while its answer is still being computed, then walks away. The answer has
// nowhere to go — and the next caller must still be served.
func TestAbandonedCallerDoesNotWedgeTheBroker(t *testing.T) {
	b := NewBroker(30 * time.Millisecond)
	defer stopWithin(t, b)

	if _, ok := askWithin(t, b, 7, time.Millisecond); ok {
		t.Fatal("Ask(7) reported success despite a 1ms timeout against 30ms of work")
	}

	if v, ok := askWithin(t, b, 21, time.Second); !ok || v != 42 {
		t.Fatalf("after an abandoned caller, Ask(21) = (%d, %v), want (42, true) — the "+
			"worker is still holding the previous answer", v, ok)
	}
}

// TestManyAbandonedCallersLeakNothing applies the pressure: thousands of
// callers give up, and neither the broker nor the runtime may accumulate state.
func TestManyAbandonedCallersLeakNothing(t *testing.T) {
	const abandoned = 2_000

	base := runtime.NumGoroutine()

	b := NewBroker(0)
	for i := 0; i < abandoned; i++ {
		b.Ask(i, time.Nanosecond)
	}

	if v, ok := askWithin(t, b, 21, time.Second); !ok || v != 42 {
		t.Fatalf("after %d abandoned callers, Ask(21) = (%d, %v), want (42, true)",
			abandoned, v, ok)
	}

	stopWithin(t, b)

	settle(t, "the broker to release every goroutine",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
