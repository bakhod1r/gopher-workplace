package registryrwbug

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func codec(name string) Codec {
	return CodecFunc(func(s string) string { return name + "(" + s + ")" })
}

func filled(t *testing.T, n int) *Registry {
	t.Helper()

	r := New()
	for i := range n {
		name := fmt.Sprintf("codec-%03d", i)
		if err := r.Register(name, codec(name)); err != nil {
			t.Fatalf("Register(%s) err = %v", name, err)
		}
	}
	return r
}

func TestRegisterAndLookup(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	c, ok := r.Lookup("gzip")
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if got := c.Encode("hi"); got != "gzip(hi)" {
		t.Errorf("Encode = %q, want gzip(hi)", got)
	}
}

func TestLookupUnknown(t *testing.T) {
	r := New()

	if _, ok := r.Lookup("gzip"); ok {
		t.Error("ok = true, want false")
	}
}

func TestRegisterRejectsDuplicate(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	if err := r.Register("gzip", codec("other")); !errors.Is(err, ErrDuplicate) {
		t.Errorf("err = %v, want ErrDuplicate", err)
	}
}

func TestUnregister(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	if !r.Unregister("gzip") {
		t.Error("Unregister = false, want true")
	}
	if _, ok := r.Lookup("gzip"); ok {
		t.Error("Lookup found a codec after Unregister")
	}
	if r.Unregister("gzip") {
		t.Error("second Unregister = true, want false")
	}
}

func TestNamesAndLen(t *testing.T) {
	r := New()
	for _, n := range []string{"zstd", "gzip", "br"} {
		r.Register(n, codec(n))
	}

	if got := r.Names(); !slices.Equal(got, []string{"br", "gzip", "zstd"}) {
		t.Errorf("Names = %v, want [br gzip zstd]", got)
	}
	if r.Len() != 3 {
		t.Errorf("Len = %d, want 3", r.Len())
	}
}

func TestEncode(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	got, err := r.Encode("gzip", "hi")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got != "gzip(hi)" {
		t.Errorf("Encode = %q, want gzip(hi)", got)
	}
	if _, err := r.Encode("brotli", "hi"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

// The difficulty dial: lookups must not exclude each other. The hook holds every
// lookup inside the critical section until all of them have arrived — which can
// only happen if they are allowed in concurrently.
func TestLookupsRunConcurrently(t *testing.T) {
	const readers = 8

	r := filled(t, 32)

	var inside sync.WaitGroup
	inside.Add(readers)
	allArrived := make(chan struct{})
	var closeOnce sync.Once
	var peak atomic.Int64
	var current atomic.Int64

	r.SetLookupHook(func() {
		n := current.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		inside.Done()
		select {
		case <-allArrived:
		case <-time.After(2 * time.Second):
		}
		current.Add(-1)
	})

	go func() {
		inside.Wait()
		closeOnce.Do(func() { close(allArrived) })
	}()

	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		for i := range readers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r.Lookup(fmt.Sprintf("codec-%03d", i))
			}()
		}
		wg.Wait()
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("only %d of %d lookups got inside the critical section at once: lookups are excluding each other",
			peak.Load(), readers)
	}

	if got := peak.Load(); got < readers {
		t.Errorf("peak concurrent lookups = %d, want %d: the read path must not take an exclusive lock", got, readers)
	}
}

func TestWriterStillExcludesReaders(t *testing.T) {
	r := filled(t, 4)

	// A registration while lookups run must not corrupt anything, and the new
	// codec must be visible afterwards.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				r.Lookup("codec-001")
			}
		}()
	}
	if err := r.Register("late", codec("late")); err != nil {
		t.Fatalf("Register err = %v", err)
	}
	wg.Wait()

	if _, ok := r.Lookup("late"); !ok {
		t.Error("a codec registered during lookups is missing")
	}
}

func TestConcurrentMixedTraffic(t *testing.T) {
	r := filled(t, 16)

	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			switch i % 4 {
			case 0:
				r.Register(fmt.Sprintf("extra-%d", i), codec("extra"))
			case 1:
				r.Unregister(fmt.Sprintf("extra-%d", i-1))
			case 2:
				r.Names()
			default:
				for range 50 {
					r.Lookup("codec-000")
				}
			}
		}()
	}
	wg.Wait()

	if _, ok := r.Lookup("codec-000"); !ok {
		t.Error("codec-000 went missing under mixed traffic")
	}
}

func TestLookupHookCanBeRemoved(t *testing.T) {
	r := filled(t, 2)

	var calls atomic.Int64
	r.SetLookupHook(func() { calls.Add(1) })
	r.Lookup("codec-000")
	r.SetLookupHook(nil)
	r.Lookup("codec-000")

	if got := calls.Load(); got != 1 {
		t.Errorf("hook called %d times, want 1", got)
	}
}
