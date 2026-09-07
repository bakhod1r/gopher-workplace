package backpressuredrop

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestPushAndPopKeepOrder(t *testing.T) {
	q := NewQueue(4)

	for i := 0; i < 4; i++ {
		q.Push(i)
	}
	for i := 0; i < 4; i++ {
		if got := q.Pop(); got != i {
			t.Fatalf("Pop() = %d, want %d", got, i)
		}
	}
}

// TestPushBlocksWhenFull is the discriminator: the writer has stalled, and the
// listener must feel it.
func TestPushBlocksWhenFull(t *testing.T) {
	q := NewQueue(4)
	for i := 0; i < 4; i++ {
		q.Push(i)
	}

	pushed := make(chan struct{})
	go func() {
		q.Push(99)
		close(pushed)
	}()

	select {
	case <-pushed:
		t.Fatal("Push returned while the queue was full — the listener never feels the " +
			"writer's backlog and the buffer grows without bound")
	case <-time.After(50 * time.Millisecond):
	}

	if got := q.Pop(); got != 0 {
		t.Fatalf("Pop() = %d, want 0", got)
	}

	select {
	case <-pushed:
	case <-time.After(waitLimit):
		t.Fatal("Push did not proceed after the writer drained a record")
	}
}

// TestBufferNeverGrowsPastCapacity is the resource ceiling: a fast listener
// against a slow writer must be held to the queue's capacity.
func TestBufferNeverGrowsPastCapacity(t *testing.T) {
	const capacity, records = 16, 20_000

	base := runtime.NumGoroutine()

	q := NewQueue(capacity)

	var produced atomic.Int64
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < records; i++ {
			q.Push(i)
			produced.Add(1)
		}
	}()

	got := make([]int, 0, records)
	for i := 0; i < records; i++ {
		got = append(got, q.Pop())

		if held := q.Buffered() + q.Overflowed(); held > capacity {
			t.Fatalf("the queue is holding %d records against a capacity of %d — this is "+
				"the out-of-memory kill", held, capacity)
		}
	}

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("the listener never finished")
	}

	for i, v := range got {
		if v != i {
			t.Fatalf("record %d = %d, want %d — records were reordered", i, v, i)
		}
	}

	settle(t, "the listener to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
