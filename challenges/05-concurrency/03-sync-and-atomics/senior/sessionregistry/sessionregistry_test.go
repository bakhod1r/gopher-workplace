package sessionregistry

import (
	"runtime"
	"testing"
	"time"
)

// await spins until cond holds, failing the test instead of hanging forever.
func await(t *testing.T, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestTouch(t *testing.T) {
	cases := []struct {
		name    string
		stored  []string
		lookup  string
		wantOK  bool
		wantHit int
	}{
		{"hit", []string{"s1"}, "s1", true, 1},
		{"miss", []string{"s1"}, "s2", false, 0},
		{"miss_on_empty_store", nil, "s1", false, 0},
		{"hit_among_many", []string{"s1", "s2", "s3"}, "s2", true, 1},
		{"empty_id_is_a_miss", []string{"s1"}, "", false, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRegistry()
			for _, id := range tc.stored {
				r.Add(&Session{ID: id, User: "ana"})
			}
			done := make(chan struct{})
			var got *Session
			var ok bool
			go func() {
				defer close(done)
				got, ok = r.Touch(tc.lookup)
			}()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("Touch deadlocked")
			}
			if ok != tc.wantOK {
				t.Fatalf("Touch(%q) ok = %v, want %v", tc.lookup, ok, tc.wantOK)
			}
			if ok && got.Hits != tc.wantHit {
				t.Errorf("Hits = %d, want %d", got.Hits, tc.wantHit)
			}
		})
	}
}

// TestRegistryUsableAfterMiss is the regression test: a lookup that finds
// nothing must leave the registry unlocked for the next request.
func TestRegistryUsableAfterMiss(t *testing.T) {
	r := NewRegistry()
	r.Add(&Session{ID: "s1", User: "ana"})

	if _, ok := r.Touch("expired"); ok {
		t.Fatal("Touch on an unknown session reported ok")
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Add(&Session{ID: "s2", User: "bo"})
		r.Touch("s1")
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("registry deadlocked after a lookup miss")
	}

	if got := r.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2", got)
	}
}

// TestConcurrentMissesAndHits hammers the store with both outcomes at once.
func TestConcurrentMissesAndHits(t *testing.T) {
	const workers = 32
	r := NewRegistry()
	r.Add(&Session{ID: "s1", User: "ana"})

	start := make(chan struct{})
	done := make(chan struct{}, workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			<-start
			if i%2 == 0 {
				r.Touch("s1")
			} else {
				r.Touch("gone")
			}
			done <- struct{}{}
		}(i)
	}
	close(start)

	finished := 0
	await(t, func() bool {
		for {
			select {
			case <-done:
				finished++
			default:
				return finished == workers
			}
		}
	}, "all lookups to finish")

	if got := r.Len(); got != 1 {
		t.Errorf("Len() = %d, want 1", got)
	}
}
