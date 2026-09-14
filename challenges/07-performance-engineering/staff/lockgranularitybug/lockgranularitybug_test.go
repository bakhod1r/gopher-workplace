package lockgranularitybug

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestGetComputesAndCaches(t *testing.T) {
	c := NewCache(func(k string) int { return len(k) })
	if got := c.Get("abcd"); got != 4 {
		t.Errorf("Get(abcd) = %d, want 4", got)
	}
	if got := c.Get("abcd"); got != 4 {
		t.Errorf("second Get(abcd) = %d, want 4", got)
	}
	if c.Misses() != 1 {
		t.Errorf("Misses = %d, want 1", c.Misses())
	}
	if c.Len() != 1 {
		t.Errorf("Len = %d, want 1", c.Len())
	}
}

func TestGetAllKeepsOrder(t *testing.T) {
	c := NewCache(func(k string) int { return len(k) })
	got := c.GetAll([]string{"a", "bb", "ccc", "bb"})
	want := []int{1, 2, 3, 2}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("GetAll()[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestLockIsFreeWhileComputing(t *testing.T) {
	var free bool
	var c *Cache
	c = NewCache(func(k string) int {
		if c.mu.TryLock() {
			free = true
			c.mu.Unlock()
		}
		return len(k)
	})
	c.Get("hello")
	if !free {
		t.Error("the cache lock was held while compute ran — expensive work must happen outside the critical section")
	}
}

func TestComputeCanReadTheCache(t *testing.T) {
	var c *Cache
	c = NewCache(func(k string) int {
		// A perfectly ordinary thing for a compute function to do: consult
		// the cache for a value it already produced.
		if v, ok := c.Peek("seed"); ok {
			return v + len(k)
		}
		return len(k)
	})
	c.data["seed"] = 100

	done := make(chan int, 1)
	go func() { done <- c.Get("abc") }()
	select {
	case got := <-done:
		if got != 103 {
			t.Errorf("Get(abc) = %d, want 103", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Get did not return within 2s — compute ran while the cache lock was held, so reading the cache from compute deadlocks")
	}
}

func TestMissesOverlap(t *testing.T) {
	const workers = 4

	entered := make(chan struct{}, workers)
	release := make(chan struct{})
	c := NewCache(func(k string) int {
		entered <- struct{}{}
		<-release
		return len(k)
	})

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c.Get("key-" + strconv.Itoa(i))
		}(i)
	}

	deadline := time.After(2 * time.Second)
	for i := 0; i < workers; i++ {
		select {
		case <-entered:
		case <-deadline:
			close(release)
			t.Fatalf("only %d of %d misses could compute at once — the cache lock serialises every computation", i, workers)
		}
	}
	close(release)

	finished := make(chan struct{})
	go func() { wg.Wait(); close(finished) }()
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("workers did not finish within 2s")
	}

	if c.Len() != workers {
		t.Errorf("Len = %d, want %d", c.Len(), workers)
	}
}

func TestConcurrentGetsStayConsistent(t *testing.T) {
	c := NewCache(func(k string) int { return len(k) * 2 })
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				k := "key-" + strconv.Itoa(j%8)
				if got := c.Get(k); got != len(k)*2 {
					t.Errorf("Get(%s) = %d, want %d", k, got, len(k)*2)
					return
				}
			}
		}()
	}
	wg.Wait()
	if c.Len() != 8 {
		t.Errorf("Len = %d, want 8", c.Len())
	}
}
