package presencefanout

import (
	"runtime"
	"sync"
	"sync/atomic"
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

func TestPublishReachesEveryClient(t *testing.T) {
	h := NewHub()

	_, a := h.Subscribe(4)
	_, b := h.Subscribe(4)

	h.Publish("online")

	for i, ch := range []<-chan string{a, b} {
		select {
		case got := <-ch:
			if got != "online" {
				t.Fatalf("client %d received %q, want %q", i, got, "online")
			}
		default:
			t.Fatalf("client %d received nothing", i)
		}
	}
}

// TestUnsubscribeEndsTheStream is the discriminator: the client's goroutine is
// ranging over its channel and has to be able to exit.
func TestUnsubscribeEndsTheStream(t *testing.T) {
	base := runtime.NumGoroutine()

	h := NewHub()
	id, ch := h.Subscribe(4)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range ch {
		}
	}()

	h.Unsubscribe(id)

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("the client's goroutine is still ranging over its stream — the " +
			"subscription was removed but never ended, and the goroutine and its socket " +
			"are held for the life of the process")
	}

	if got := h.Subscribers(); got != 0 {
		t.Fatalf("Subscribers() = %d, want 0", got)
	}

	settle(t, "the client goroutine to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestUnsubscribedClientGetsNoMoreUpdates keeps the other half of the contract.
func TestUnsubscribedClientGetsNoMoreUpdates(t *testing.T) {
	h := NewHub()
	id, ch := h.Subscribe(4)
	other, remaining := h.Subscribe(4)
	_ = other

	h.Unsubscribe(id)
	h.Publish("after")

	var got []string
	for v := range ch {
		got = append(got, v)
	}
	if len(got) != 0 {
		t.Fatalf("an unsubscribed client received %v, want nothing", got)
	}

	select {
	case v := <-remaining:
		if v != "after" {
			t.Fatalf("the remaining client received %q, want %q", v, "after")
		}
	default:
		t.Fatal("the remaining client received nothing")
	}
}

// TestUnsubscribeTwiceIsHarmless covers the repeated disconnect.
func TestUnsubscribeTwiceIsHarmless(t *testing.T) {
	h := NewHub()
	id, ch := h.Subscribe(1)

	h.Unsubscribe(id)
	h.Unsubscribe(id)
	h.Unsubscribe(9999)

	for range ch {
	}
}

// TestChurnLeavesNothingRunning applies the pressure: clients connect and
// disconnect constantly.
func TestChurnLeavesNothingRunning(t *testing.T) {
	const clients = 2_000

	base := runtime.NumGoroutine()

	h := NewHub()

	var wg sync.WaitGroup
	var seen atomic.Int64
	for i := 0; i < clients; i++ {
		id, ch := h.Subscribe(2)

		wg.Add(1)
		go func() {
			defer wg.Done()
			for range ch {
				seen.Add(1)
			}
		}()

		h.Publish("tick")
		h.Unsubscribe(id)
	}

	drained := make(chan struct{})
	go func() {
		wg.Wait()
		close(drained)
	}()
	select {
	case <-drained:
	case <-time.After(waitLimit):
		t.Fatal("client goroutines are still ranging over closed subscriptions")
	}

	if got := h.Subscribers(); got != 0 {
		t.Fatalf("Subscribers() = %d, want 0", got)
	}

	settle(t, "the client goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
