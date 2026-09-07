package rpcreply

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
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
	}
	t.Fatalf("timed out waiting for %s", what)
}

func lookup(key string) string { return strings.ToUpper(key) }

func TestCallGetsItsReply(t *testing.T) {
	in := make(chan Request)
	done := make(chan int, 1)
	go func() { done <- Serve(in, lookup) }()

	for _, key := range []string{"a", "b", "c"} {
		resp, ok := Call(in, key, nil)
		if !ok {
			t.Fatalf("Call(%q) gave up", key)
		}
		if resp.Key != key || resp.Value != lookup(key) {
			t.Fatalf("Call(%q) = %+v, want {%q %q}", key, resp, key, lookup(key))
		}
	}

	close(in)
	select {
	case served := <-done:
		if served != 3 {
			t.Fatalf("Serve() = %d, want 3", served)
		}
	case <-time.After(waitLimit):
		t.Fatal("Serve did not return after its input closed")
	}
}

func TestCallGivesUpOnCancel(t *testing.T) {
	in := make(chan Request)
	cancel := make(chan struct{})
	close(cancel)

	got := make(chan bool, 1)
	go func() {
		_, ok := Call(in, "a", cancel)
		got <- ok
	}()

	select {
	case ok := <-got:
		if ok {
			t.Fatal("Call reported success with a cancelled caller and no server")
		}
	case <-time.After(waitLimit):
		t.Fatal("Call ignored its cancel channel")
	}
}

// TestAbandonedCallerDoesNotStallTheServer is the discriminator: one caller
// walks away from its request, and every caller behind it must still be served.
func TestAbandonedCallerDoesNotStallTheServer(t *testing.T) {
	in := make(chan Request)
	go Serve(in, lookup)

	// A caller that sent its request and then gave up. Nobody will ever read
	// this reply channel.
	in <- NewRequest("abandoned")

	got := make(chan Response, 1)
	go func() {
		resp, _ := Call(in, "next", nil)
		got <- resp
	}()

	select {
	case resp := <-got:
		if resp.Value != lookup("next") {
			t.Fatalf("Call(\"next\") = %+v, want value %q", resp, lookup("next"))
		}
	case <-time.After(waitLimit):
		t.Fatal("the server is stuck sending a reply nobody is waiting for — one " +
			"caller that gave up has taken the whole server down with it")
	}

	close(in)
}

// TestServerSurvivesManyAbandonedCallers is the scale form: under a client
// timeout storm most callers walk away, and the server must keep answering.
func TestServerSurvivesManyAbandonedCallers(t *testing.T) {
	const (
		abandoned = 2_000
		waiting   = 200
	)

	base := runtime.NumGoroutine()

	in := make(chan Request)
	served := make(chan int, 1)
	go func() { served <- Serve(in, lookup) }()

	sent := make(chan struct{})
	go func() {
		for i := 0; i < abandoned; i++ {
			in <- NewRequest(fmt.Sprintf("gone-%d", i))
		}
		close(sent)
	}()

	select {
	case <-sent:
	case <-time.After(waitLimit):
		t.Fatal("the server stopped taking requests — it is blocked on a reply " +
			"channel whose caller has gone")
	}

	var wg sync.WaitGroup
	bad := make(chan string, waiting)
	for i := 0; i < waiting; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", i)
			resp, ok := Call(in, key, nil)
			if !ok || resp.Value != lookup(key) {
				bad <- key
			}
		}(i)
	}

	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()

	select {
	case <-finished:
	case <-time.After(waitLimit):
		t.Fatal("the server stopped answering after callers gave up on their replies")
	}

	close(bad)
	for key := range bad {
		t.Fatalf("caller %q got no answer", key)
	}

	close(in)
	select {
	case n := <-served:
		if n != abandoned+waiting {
			t.Fatalf("Serve() = %d, want %d", n, abandoned+waiting)
		}
	case <-time.After(waitLimit):
		t.Fatal("Serve did not return after its input closed")
	}

	settle(t, "the callers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
