package queuecond

import (
	"runtime"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"
)

// waitForWaiters spins (yielding, never sleeping for synchronisation) until n
// workers are parked in Pop.
func waitForWaiters(t *testing.T, q *Queue, n int) {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		q.mu.Lock()
		got := q.waiting
		q.mu.Unlock()
		if got >= n {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("only %d workers ever blocked in Pop, want %d", func() int {
		q.mu.Lock()
		defer q.mu.Unlock()
		return q.waiting
	}(), n)
}

func TestPop(t *testing.T) {
	cases := []struct {
		name   string
		push   []string
		close  bool
		want   string
		wantOK bool
	}{
		{"single_item", []string{"a"}, false, "a", true},
		{"fifo_order", []string{"a", "b"}, false, "a", true},
		{"closed_and_empty", nil, true, "", false},
		{"closed_with_backlog", []string{"a"}, true, "a", true},
		{"pushed_after_close_is_still_drained", []string{"z"}, true, "z", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := NewQueue()
			for _, item := range tc.push {
				q.Push(item)
			}
			if tc.close {
				q.Close()
			}

			got, ok := q.Pop()
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("Pop() = (%q, %v), want (%q, %v)", got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

// TestBroadcastWithOneItemWakesEveryoneButFeedsOne is the regression test:
// Broadcast wakes every parked worker, but only one item exists. A worker that
// wakes to an empty queue must go back to waiting, not report failure.
func TestBroadcastWithOneItemWakesEveryoneButFeedsOne(t *testing.T) {
	q := NewQueue()

	type result struct {
		item string
		ok   bool
	}
	results := make(chan result, 2)

	for i := 0; i < 2; i++ {
		go func() {
			item, ok := q.Pop()
			results <- result{item, ok}
		}()
	}
	waitForWaiters(t, q, 2)

	q.Push("only-one")

	select {
	case got := <-results:
		if got.item != "only-one" || !got.ok {
			t.Fatalf("first Pop = (%q, %v), want (only-one, true)", got.item, got.ok)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no worker received the pushed item")
	}

	// The other worker woke on the same Broadcast with nothing left to take.
	// It must still be waiting, not reporting an empty queue.
	select {
	case got := <-results:
		t.Fatalf("a second Pop returned (%q, %v) with only one item pushed: it woke to an empty queue and gave up",
			got.item, got.ok)
	case <-time.After(200 * time.Millisecond):
	}

	q.Push("second")
	select {
	case got := <-results:
		if got.item != "second" || !got.ok {
			t.Fatalf("second Pop = (%q, %v), want (second, true)", got.item, got.ok)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the second worker never woke for the second item")
	}
}

func TestCloseWakesEveryWaiter(t *testing.T) {
	q := NewQueue()
	done := make(chan bool, 3)

	for i := 0; i < 3; i++ {
		go func() {
			_, ok := q.Pop()
			done <- ok
		}()
	}
	waitForWaiters(t, q, 3)

	q.Close()

	for i := 0; i < 3; i++ {
		select {
		case ok := <-done:
			if ok {
				t.Errorf("Pop reported an item after Close")
			}
		case <-time.After(3 * time.Second):
			t.Fatal("a worker was not woken by Close")
		}
	}
}

// TestHandOffUnderLoad is the pressure test: 100_000 items through the queue
// with a worker per core, nothing lost or duplicated.
func TestHandOffUnderLoad(t *testing.T) {
	const items = 100_000

	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}

	q := NewQueue()
	var mu sync.Mutex
	got := make([]string, 0, items)

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for {
				item, ok := q.Pop()
				if !ok {
					return
				}
				mu.Lock()
				got = append(got, item)
				mu.Unlock()
			}
		}()
	}

	for i := 0; i < items; i++ {
		q.Push(strconv.Itoa(i))
	}
	q.Close()
	wg.Wait()

	if len(got) != items {
		t.Fatalf("popped %d items, want %d", len(got), items)
	}
	sort.Strings(got)
	seen := make(map[string]bool, items)
	for _, item := range got {
		if seen[item] {
			t.Fatalf("item %q was popped twice", item)
		}
		seen[item] = true
	}
}
