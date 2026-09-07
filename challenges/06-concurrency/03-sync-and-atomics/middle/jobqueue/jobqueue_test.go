package jobqueue

import (
	"strconv"
	"sync"
	"testing"
)

func TestQueuePushPop(t *testing.T) {
	cases := []struct {
		name     string
		capacity int
		push     []string
		popCount int
		wantIDs  []string
		wantLen  int
		wantCap  int
	}{
		{"single_job", 4, []string{"a"}, 1, []string{"a"}, 0, 4},
		{"fifo_order", 4, []string{"a", "b", "c"}, 3, []string{"a", "b", "c"}, 0, 4},
		{"partial_drain", 4, []string{"a", "b", "c"}, 2, []string{"a", "b"}, 1, 4},
		{"capacity_clamped_low", 0, []string{"a"}, 1, []string{"a"}, 0, 1},
		{"capacity_clamped_negative", -5, []string{"a"}, 1, []string{"a"}, 0, 1},
		{"exactly_full", 2, []string{"a", "b"}, 2, []string{"a", "b"}, 0, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := NewQueue(tc.capacity)
			if got := q.Cap(); got != tc.wantCap {
				t.Fatalf("Cap() = %d, want %d", got, tc.wantCap)
			}
			for _, id := range tc.push {
				if !q.Push(Job{ID: id}) {
					t.Fatalf("Push(%q) = false, want true", id)
				}
			}
			for i, want := range tc.wantIDs {
				if i >= tc.popCount {
					break
				}
				job, ok := q.Pop()
				if !ok {
					t.Fatalf("Pop() #%d reported closed", i)
				}
				if job.ID != want {
					t.Errorf("Pop() #%d = %q, want %q", i, job.ID, want)
				}
			}
			if got := q.Len(); got != tc.wantLen {
				t.Errorf("Len() = %d, want %d", got, tc.wantLen)
			}
		})
	}
}

func TestQueueClose(t *testing.T) {
	q := NewQueue(2)
	if !q.Push(Job{ID: "kept"}) {
		t.Fatal("Push before Close = false, want true")
	}
	q.Close()
	q.Close() // idempotent

	if q.Push(Job{ID: "rejected"}) {
		t.Error("Push after Close = true, want false")
	}
	job, ok := q.Pop()
	if !ok || job.ID != "kept" {
		t.Errorf("Pop() after Close = %+v, %v; want kept job", job, ok)
	}
	if _, ok := q.Pop(); ok {
		t.Error("Pop() on drained closed queue = true, want false")
	}
}

// TestQueueBlocksWhenFull pushes more jobs than the queue can hold from a
// second goroutine; the pushes can only finish as the main goroutine pops.
func TestQueueBlocksWhenFull(t *testing.T) {
	q := NewQueue(1)
	const n = 50

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < n; i++ {
			if !q.Push(Job{ID: strconv.Itoa(i), Priority: i}) {
				t.Errorf("Push(%d) = false, want true", i)
				return
			}
		}
	}()

	for i := 0; i < n; i++ {
		job, ok := q.Pop()
		if !ok {
			t.Fatalf("Pop() #%d reported closed", i)
		}
		if job.ID != strconv.Itoa(i) {
			t.Fatalf("Pop() #%d = %q, want %q", i, job.ID, strconv.Itoa(i))
		}
		if got := q.Len(); got > q.Cap() {
			t.Fatalf("Len() = %d exceeds Cap() = %d", got, q.Cap())
		}
	}
	<-done
}

func TestQueueProducersConsumers(t *testing.T) {
	const producers, consumers, perProducer = 4, 3, 40
	q := NewQueue(8)

	var prod sync.WaitGroup
	prod.Add(producers)
	for p := 0; p < producers; p++ {
		go func(p int) {
			defer prod.Done()
			for i := 0; i < perProducer; i++ {
				id := strconv.Itoa(p) + "-" + strconv.Itoa(i)
				if !q.Push(Job{ID: id, Priority: i}) {
					t.Errorf("Push(%q) = false, want true", id)
					return
				}
			}
		}(p)
	}

	var mu sync.Mutex
	seen := make(map[string]int)
	var cons sync.WaitGroup
	cons.Add(consumers)
	for c := 0; c < consumers; c++ {
		go func() {
			defer cons.Done()
			for {
				job, ok := q.Pop()
				if !ok {
					return
				}
				mu.Lock()
				seen[job.ID]++
				mu.Unlock()
			}
		}()
	}

	prod.Wait()
	q.Close()
	cons.Wait()

	if len(seen) != producers*perProducer {
		t.Fatalf("distinct jobs consumed = %d, want %d", len(seen), producers*perProducer)
	}
	for id, count := range seen {
		if count != 1 {
			t.Errorf("job %q consumed %d times, want 1", id, count)
		}
	}
	if got := q.Len(); got != 0 {
		t.Errorf("Len() after drain = %d, want 0", got)
	}
}
