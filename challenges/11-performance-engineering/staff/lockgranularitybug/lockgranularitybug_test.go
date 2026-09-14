package lockgranularitybug

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetLoadsOnMiss(t *testing.T) {
	c := NewCache(func(k string) int { return len(k) })
	if got := c.Get("abc"); got != 3 {
		t.Errorf("Get = %d, want 3", got)
	}
	if c.Len() != 1 {
		t.Errorf("Len = %d, want 1", c.Len())
	}
}

func TestGetServesFromCache(t *testing.T) {
	var calls atomic.Int64
	c := NewCache(func(k string) int { calls.Add(1); return 7 })
	c.Get("a")
	c.Get("a")
	if got := calls.Load(); got != 1 {
		t.Errorf("loader ran %d times, want 1", got)
	}
}

func TestMissesLoadConcurrently(t *testing.T) {
	const n = 4
	entered := make(chan struct{}, n)
	release := make(chan struct{})
	c := NewCache(func(k string) int {
		entered <- struct{}{}
		<-release
		return len(k)
	})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c.Get(string(rune('a' + i)))
		}(i)
	}
	timeout := time.After(2 * time.Second)
	for i := 0; i < n; i++ {
		select {
		case <-entered:
		case <-timeout:
			close(release)
			wg.Wait()
			t.Fatalf("only %d of %d loads started — the lock must not be held across the loader", i, n)
		}
	}
	close(release)
	wg.Wait()
	if c.Len() != n {
		t.Errorf("Len = %d, want %d", c.Len(), n)
	}
}

func TestConcurrentGetsAreSafe(t *testing.T) {
	c := NewCache(func(k string) int { return len(k) })
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				c.Get("key")
			}
		}()
	}
	wg.Wait()
	if c.Len() != 1 {
		t.Errorf("Len = %d, want 1", c.Len())
	}
}
