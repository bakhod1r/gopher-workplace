package leaderelect

import (
	"fmt"
	"sync"
	"testing"
)

func TestAcquireSequential(t *testing.T) {
	cases := []struct {
		name       string
		acquires   []string
		wantResult []bool
		wantLeader string
	}{
		{"first_wins", []string{"node-a"}, []bool{true}, "node-a"},
		{"second_loses", []string{"node-a", "node-b"}, []bool{true, false}, "node-a"},
		{"same_node_twice", []string{"node-a", "node-a"}, []bool{true, false}, "node-a"},
		{"three_replicas", []string{"a", "b", "c"}, []bool{true, false, false}, "a"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := NewElection()
			for i, node := range tc.acquires {
				if got := e.Acquire(node); got != tc.wantResult[i] {
					t.Fatalf("Acquire(%q) #%d = %v, want %v", node, i, got, tc.wantResult[i])
				}
			}
			if got := e.Leader(); got != tc.wantLeader {
				t.Errorf("Leader() = %q, want %q", got, tc.wantLeader)
			}
			if got := e.Winners(); got != 1 {
				t.Errorf("Winners() = %d, want 1", got)
			}
		})
	}
}

func TestReleaseOpensNextTerm(t *testing.T) {
	e := NewElection()
	if !e.Acquire("node-a") {
		t.Fatal("first Acquire = false, want true")
	}
	e.Release()
	if got := e.Leader(); got != "" {
		t.Errorf("Leader() after Release = %q, want empty", got)
	}
	if !e.Acquire("node-b") {
		t.Fatal("Acquire after Release = false, want true")
	}
	if got := e.Leader(); got != "node-b" {
		t.Errorf("Leader() = %q, want node-b", got)
	}
}

// TestOnlyOneLeaderPerTerm is the regression test: whole replica sets race for
// the lease, term after term, and every term must have exactly one winner.
func TestOnlyOneLeaderPerTerm(t *testing.T) {
	const (
		terms    = 200
		replicas = 32
	)
	for term := 0; term < terms; term++ {
		e := NewElection()
		start := make(chan struct{})
		won := make([]bool, replicas)
		var wg sync.WaitGroup
		wg.Add(replicas)
		for i := 0; i < replicas; i++ {
			go func(i int) {
				defer wg.Done()
				<-start
				won[i] = e.Acquire(fmt.Sprintf("node-%d", i))
			}(i)
		}
		close(start)
		wg.Wait()

		winners := 0
		for _, w := range won {
			if w {
				winners++
			}
		}
		if winners != 1 {
			t.Fatalf("term %d elected %d leaders, want exactly 1", term, winners)
		}
		if got := e.Winners(); got != 1 {
			t.Fatalf("term %d: Winners() = %d, want 1", term, got)
		}
	}
}
