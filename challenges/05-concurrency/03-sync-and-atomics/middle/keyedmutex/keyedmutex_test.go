package keyedmutex

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

func TestLockerDoRunsF(t *testing.T) {
	cases := []struct {
		name     string
		keys     []string
		wantRuns int
		wantKeys int
	}{
		{"single_call", []string{"cust-1"}, 1, 0},
		{"same_key_twice", []string{"cust-1", "cust-1"}, 2, 0},
		{"two_keys", []string{"cust-1", "cust-2"}, 2, 0},
		{"empty_key", []string{""}, 1, 0},
		{"many_keys", []string{"a", "b", "c", "d", "a"}, 5, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLocker()
			runs := 0
			for _, k := range tc.keys {
				l.Do(k, func() { runs++ })
			}
			if runs != tc.wantRuns {
				t.Errorf("f ran %d times, want %d", runs, tc.wantRuns)
			}
			if got := l.Keys(); got != tc.wantKeys {
				t.Errorf("Keys() = %d, want %d — entries must be released", got, tc.wantKeys)
			}
			if got := l.Held(); got != 0 {
				t.Errorf("Held() = %d, want 0", got)
			}
		})
	}
}

func TestLockerReleasesEntryOnPanic(t *testing.T) {
	l := NewLocker()
	func() {
		defer func() { _ = recover() }()
		l.Do("cust-1", func() { panic("handler blew up") })
	}()

	// The key's mutex must not be left locked, or this call would hang.
	ran := false
	l.Do("cust-1", func() { ran = true })
	if !ran {
		t.Error("a later Do on the same key did not run")
	}
}

// TestLockerSerialisesSameKey has many goroutines mutate the same unguarded
// map entry through Do. Without a real per-key lock this both races and loses
// updates.
func TestLockerSerialisesSameKey(t *testing.T) {
	const keys, perKey = 8, 40
	l := NewLocker()

	// One counter per key. Distinct elements are independent, so the only
	// possible race is two goroutines sharing a key — which Do must prevent.
	balances := make([]int, keys)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(keys * perKey)
	for k := 0; k < keys; k++ {
		k := k
		key := "cust-" + strconv.Itoa(k)
		for i := 0; i < perKey; i++ {
			go func() {
				defer wg.Done()
				<-start
				l.Do(key, func() {
					// Safe only because Do serialises calls for this key.
					balances[k]++
				})
			}()
		}
	}
	close(start)
	wg.Wait()

	for k := 0; k < keys; k++ {
		if got := balances[k]; got != perKey {
			t.Errorf("balance for cust-%d = %d, want %d", k, got, perKey)
		}
	}
	if got := l.Keys(); got != 0 {
		t.Errorf("Keys() = %d after everything finished, want 0 — the registry leaks", got)
	}
	if got := l.Held(); got != 0 {
		t.Errorf("Held() = %d, want 0", got)
	}
}

// TestLockerOneAtATimePerKey checks the mutual exclusion directly.
func TestLockerOneAtATimePerKey(t *testing.T) {
	const workers = 32
	l := NewLocker()

	var inside atomic.Int64
	var maxInside atomic.Int64

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-start
			l.Do("hot-key", func() {
				n := inside.Add(1)
				for {
					m := maxInside.Load()
					if n <= m || maxInside.CompareAndSwap(m, n) {
						break
					}
				}
				inside.Add(-1)
			})
		}()
	}
	close(start)
	wg.Wait()

	if got := maxInside.Load(); got != 1 {
		t.Errorf("%d goroutines were inside the same key at once, want 1", got)
	}
}

// TestLockerDifferentKeysRunConcurrently proves the lock is per key rather
// than global: two keys must be able to be inside f at the same moment. With
// one global mutex this deadlocks.
func TestLockerDifferentKeysRunConcurrently(t *testing.T) {
	l := NewLocker()

	aInside := make(chan struct{})
	bInside := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()
		l.Do("key-a", func() {
			close(aInside)
			<-bInside // cannot return until B is also inside
		})
	}()
	go func() {
		defer wg.Done()
		l.Do("key-b", func() {
			<-aInside
			close(bInside)
		})
	}()
	wg.Wait()

	if got := l.Keys(); got != 0 {
		t.Errorf("Keys() = %d, want 0", got)
	}
}

// TestLockerManyDistinctKeys checks the registry does not grow without bound
// when a service sees a large, mostly-unique key space.
func TestLockerManyDistinctKeys(t *testing.T) {
	const workers, perWorker = 16, 60
	l := NewLocker()

	var calls atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				key := "order-" + strconv.Itoa(w) + "-" + strconv.Itoa(i)
				l.Do(key, func() { calls.Add(1) })
			}
		}(w)
	}
	close(start)
	wg.Wait()

	if got, want := calls.Load(), int64(workers*perWorker); got != want {
		t.Errorf("f ran %d times, want %d", got, want)
	}
	if got := l.Keys(); got != 0 {
		t.Errorf("Keys() = %d, want 0 — %d distinct keys must not all be retained", got, workers*perWorker)
	}
}
