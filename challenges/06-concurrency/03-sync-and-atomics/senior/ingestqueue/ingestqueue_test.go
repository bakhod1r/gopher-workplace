package ingestqueue

import (
	"runtime"
	"sort"
	"testing"
	"time"
)

// await spins until cond holds, failing the test instead of hanging forever.
func await(t *testing.T, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestPopAfterPush(t *testing.T) {
	cases := []struct {
		name  string
		push  []string
		pops  int
		want  []string
		depth int
	}{
		{"single_item", []string{"evt-1"}, 1, []string{"evt-1"}, 0},
		{"fifo_order", []string{"a", "b", "c"}, 3, []string{"a", "b", "c"}, 0},
		{"partial_drain", []string{"a", "b", "c"}, 2, []string{"a", "b"}, 1},
		{"single_of_many", []string{"x", "y"}, 1, []string{"x"}, 1},
		{"repeated_payloads", []string{"a", "a"}, 2, []string{"a", "a"}, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := NewQueue()
			for _, item := range tc.push {
				q.Push(item)
			}
			got := make([]string, 0, tc.pops)
			for i := 0; i < tc.pops; i++ {
				got = append(got, q.Pop())
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("pops = %v, want %v", got, tc.want)
				}
			}
			if q.Len() != tc.depth {
				t.Errorf("Len() = %d, want %d", q.Len(), tc.depth)
			}
		})
	}
}

// TestPopBlocksUntilPush is the regression test: a consumer that finds the
// queue empty must park safely and be handed the next payload.
func TestPopBlocksUntilPush(t *testing.T) {
	q := NewQueue()
	got := make(chan string, 1)
	go func() { got <- q.Pop() }()

	await(t, func() bool { return q.Waiting() == 1 }, "the consumer to park in Pop")
	q.Push("evt-late")

	select {
	case item := <-got:
		if item != "evt-late" {
			t.Fatalf("Pop() = %q, want evt-late", item)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Pop did not return after a Push")
	}
	if q.Len() != 0 {
		t.Errorf("Len() = %d, want 0", q.Len())
	}
}

// TestConcurrentProducersAndConsumers runs the real shape: several listeners
// pushing while several parsers pop.
func TestConcurrentProducersAndConsumers(t *testing.T) {
	const n = 24
	q := NewQueue()

	got := make(chan string, n)
	for i := 0; i < n; i++ {
		go func() { got <- q.Pop() }()
	}
	await(t, func() bool { return q.Waiting() == n }, "all consumers to park")

	for i := 0; i < n; i++ {
		go func(i int) { q.Push(string(rune('a' + i))) }(i)
	}

	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		select {
		case item := <-got:
			out = append(out, item)
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of %d consumers were served", len(out), n)
		}
	}
	sort.Strings(out)
	for i := 0; i < n; i++ {
		if want := string(rune('a' + i)); out[i] != want {
			t.Fatalf("payload %d = %q, want %q", i, out[i], want)
		}
	}
	if q.Len() != 0 {
		t.Errorf("Len() = %d, want 0", q.Len())
	}
}
