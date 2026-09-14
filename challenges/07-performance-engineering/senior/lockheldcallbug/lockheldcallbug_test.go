package lockheldcallbug

import (
	"sort"
	"testing"
	"time"
)

func TestRangeVisitsEveryEntry(t *testing.T) {
	r := New()
	r.Set("a", 1)
	r.Set("b", 2)
	var got []string
	r.Range(func(k string, v int) { got = append(got, k) })
	sort.Strings(got)
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("Range visited %v, want [a b]", got)
	}
}

func TestLockIsNotHeldDuringTheCallback(t *testing.T) {
	r := New()
	r.Set("a", 1)
	r.Range(func(k string, v int) {
		if !r.mu.TryLock() {
			t.Fatal("the registry lock is still held while the callback runs")
		}
		r.mu.Unlock()
	})
}

func TestCallbackMayReenterTheRegistry(t *testing.T) {
	r := New()
	r.Set("a", 1)
	done := make(chan int, 1)
	go func() {
		r.Range(func(k string, v int) {
			got, _ := r.Get(k)
			done <- got
		})
	}()
	select {
	case got := <-done:
		if got != 1 {
			t.Errorf("Get inside the callback = %d, want 1", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a callback that reads the registry deadlocked on the lock Range still holds")
	}
}

func TestRangeReleasesTheLockAfterwards(t *testing.T) {
	r := New()
	r.Set("a", 1)
	r.Range(func(string, int) {})
	if !r.mu.TryLock() {
		t.Fatal("the lock is still held after Range returned")
	}
	r.mu.Unlock()
}

func TestRangeOnEmptyRegistry(t *testing.T) {
	r := New()
	calls := 0
	r.Range(func(string, int) { calls++ })
	if calls != 0 {
		t.Errorf("callback ran %d times, want 0", calls)
	}
}
