package rwlockstarvebug

import (
	"sync"
	"testing"
	"time"
)

func TestGetReadsValues(t *testing.T) {
	tab := NewTable(map[string]int{"a": 1})
	if v, ok := tab.Get("a"); v != 1 || !ok {
		t.Errorf("Get = %d, %v, want 1, true", v, ok)
	}
	if _, ok := tab.Get("zz"); ok {
		t.Errorf("ok = true, want false")
	}
}

func TestSetThenGet(t *testing.T) {
	tab := NewTable(nil)
	tab.Set("k", 5)
	if v, _ := tab.Get("k"); v != 5 {
		t.Errorf("Get = %d, want 5", v)
	}
}

func TestReadersRunConcurrently(t *testing.T) {
	const readers = 4
	tab := NewTable(map[string]int{"a": 1})
	var wg sync.WaitGroup
	inside := make(chan struct{}, readers)
	release := make(chan struct{})
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tab.mu.RLock()
			inside <- struct{}{}
			<-release
			tab.mu.RUnlock()
		}()
	}
	timeout := time.After(2 * time.Second)
	for i := 0; i < readers; i++ {
		select {
		case <-inside:
		case <-timeout:
			t.Fatalf("only %d of %d readers got in at once — reads must not take the write lock", i, readers)
		}
	}
	close(release)
	wg.Wait()
}

func TestGetTakesTheReadLock(t *testing.T) {
	tab := NewTable(map[string]int{"a": 1})
	held := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		tab.mu.RLock()
		close(held)
		time.Sleep(200 * time.Millisecond)
		tab.mu.RUnlock()
	}()
	<-held
	finished := make(chan struct{})
	go func() { defer close(finished); tab.Get("a") }()
	select {
	case <-finished:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Get blocked behind another reader — it must take the read lock, not the write lock")
	}
	<-done
}

func TestWritesStillExclude(t *testing.T) {
	tab := NewTable(nil)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			tab.Set("k", i)
			tab.Get("k")
		}(i)
	}
	wg.Wait()
}
