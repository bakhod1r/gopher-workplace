package tokenbucket

import (
	"sync"
	"testing"
)

func TestAllowBurst(t *testing.T) {
	b := New(1, 3)
	for i := 0; i < 3; i++ {
		if !b.Allow(0) {
			t.Fatalf("call %d denied, want allowed: burst is 3", i)
		}
	}
	if b.Allow(0) {
		t.Error("call 4 allowed, want denied: the bucket is empty")
	}
}

func TestAllowRefill(t *testing.T) {
	b := New(1, 1)
	if !b.Allow(1) {
		t.Fatal("first call denied")
	}
	if b.Allow(1) {
		t.Fatal("second call at the same instant allowed")
	}
	if b.Allow(int64(1) + 500_000_000) {
		t.Error("allowed after half a second at 1/s, want denied")
	}
	if !b.Allow(int64(1) + 1_000_000_000) {
		t.Error("denied after a full second at 1/s, want allowed")
	}
}

func TestAllowCapsAtBurst(t *testing.T) {
	b := New(1000, 2)
	b.Allow(1)
	b.Allow(1)
	b.Allow(int64(1) + 10_000_000_000) // 10s of refill at 1000/s
	allowed := 0
	for i := 0; i < 10; i++ {
		if b.Allow(int64(1) + 10_000_000_000) {
			allowed++
		}
	}
	if allowed != 1 {
		t.Errorf("allowed %d more, want 1: refill must cap at burst", allowed)
	}
}

func TestAllowIgnoresBackwardsTime(t *testing.T) {
	b := New(1, 1)
	b.Allow(5_000_000_000)
	if b.Allow(1) {
		t.Error("a clock that went backwards granted a token")
	}
}

func TestAllowConcurrent(t *testing.T) {
	b := New(0, 100)
	var wg sync.WaitGroup
	var mu sync.Mutex
	granted := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				if b.Allow(1) {
					mu.Lock()
					granted++
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	if granted != 100 {
		t.Errorf("granted = %d, want exactly 100", granted)
	}
}
