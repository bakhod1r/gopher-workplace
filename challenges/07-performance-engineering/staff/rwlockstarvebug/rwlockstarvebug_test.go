package rwlockstarvebug

import (
	"strconv"
	"testing"
	"time"
)

func newLoaded(n int) *Registry {
	r := NewRegistry()
	for i := 0; i < n; i++ {
		r.Set("/ep"+strconv.Itoa(i), i)
	}
	return r
}

func TestGetAndSet(t *testing.T) {
	r := NewRegistry()
	r.Set("/a", 3)
	if got := r.Get("/a"); got != 3 {
		t.Errorf("Get = %d, want 3", got)
	}
	if got := r.Get("/missing"); got != 0 {
		t.Errorf("Get of an absent key = %d, want 0", got)
	}
}

func TestKeys(t *testing.T) {
	r := newLoaded(4)
	if got := len(r.Keys()); got != 4 {
		t.Errorf("len(Keys) = %d, want 4", got)
	}
}

// Passes with the bug present: with no writer contending, nesting the read
// lock inside itself succeeds.
func TestTotalUncontended(t *testing.T) {
	r := newLoaded(10)
	if got := r.Total(); got != 45 {
		t.Errorf("Total = %d, want 45", got)
	}
}

func TestTotalEmpty(t *testing.T) {
	if got := NewRegistry().Total(); got != 0 {
		t.Errorf("Total of empty registry = %d, want 0", got)
	}
}

// Staff dial: a writer queued in the middle of a read must not be able to
// wedge the reader. The hook makes the interleaving deterministic — a writer
// is parked on the write lock before the loop reaches its second key.
func TestTotalWithAWriterQueuedMidRead(t *testing.T) {
	r := newLoaded(50)

	writerStarted := make(chan struct{})
	r.beforeEach = func(i int) {
		if i != 0 {
			return
		}
		go func() {
			close(writerStarted)
			r.Set("/ep0", 0)
		}()
		<-writerStarted
		// Give the writer time to park on the write lock, which blocks every
		// read lock acquired after it.
		time.Sleep(100 * time.Millisecond)
	}

	done := make(chan int, 1)
	go func() { done <- r.Total() }()

	select {
	case got := <-done:
		if got != 1225 {
			t.Errorf("Total = %d, want 1225", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Total did not return within 2s — the read path took the read lock a second time while a writer was queued, and RWMutex is not reentrant")
	}
}

func TestConcurrentReadersAndWriters(t *testing.T) {
	r := newLoaded(20)

	done := make(chan struct{})
	stop := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 200; i++ {
			select {
			case <-stop:
				return
			default:
			}
			r.Total()
		}
	}()
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			r.Set("/ep0", 0)
		}
	}()

	select {
	case <-done:
		close(stop)
	case <-time.After(2 * time.Second):
		close(stop)
		t.Fatal("200 Totals did not finish within 2s under concurrent writes — the read path deadlocked against a queued writer")
	}
}
