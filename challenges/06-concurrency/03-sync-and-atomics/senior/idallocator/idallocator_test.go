package idallocator

import (
	"sync"
	"testing"
)

func TestNextSequential(t *testing.T) {
	cases := []struct {
		name      string
		limit     int64
		draws     int
		wantIDs   []int64
		wantOK    []bool
		wantLeft  int64
		wantTaken int64
	}{
		{"single_id", 1, 1, []int64{0}, []bool{true}, 0, 1},
		{"two_ids", 2, 2, []int64{0, 1}, []bool{true, true}, 0, 2},
		{"exhausted_block", 1, 2, []int64{0, 0}, []bool{true, false}, 0, 1},
		{"empty_block", 0, 1, []int64{0}, []bool{false}, 0, 0},
		{"partial_use", 5, 2, []int64{0, 1}, []bool{true, true}, 3, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := NewAllocator(tc.limit)
			for i := 0; i < tc.draws; i++ {
				id, ok := a.Next()
				if id != tc.wantIDs[i] || ok != tc.wantOK[i] {
					t.Fatalf("Next() #%d = %d, %v, want %d, %v", i, id, ok, tc.wantIDs[i], tc.wantOK[i])
				}
			}
			if got := a.Remaining(); got != tc.wantLeft {
				t.Errorf("Remaining() = %d, want %d", got, tc.wantLeft)
			}
			if got := a.Issued(); got != tc.wantTaken {
				t.Errorf("Issued() = %d, want %d", got, tc.wantTaken)
			}
		})
	}
}

// TestNoDuplicateIDs is the regression test: whole worker pools draw from the
// same block at once, and two customers must never share an order ID.
func TestNoDuplicateIDs(t *testing.T) {
	const (
		rounds  = 100
		workers = 32
	)
	for round := 0; round < rounds; round++ {
		a := NewAllocator(workers)

		start := make(chan struct{})
		ids := make([]int64, workers)
		oks := make([]bool, workers)
		var wg sync.WaitGroup
		wg.Add(workers)
		for i := 0; i < workers; i++ {
			go func(i int) {
				defer wg.Done()
				<-start
				ids[i], oks[i] = a.Next()
			}(i)
		}
		close(start)
		wg.Wait()

		seen := map[int64]bool{}
		for i, ok := range oks {
			if !ok {
				t.Fatalf("round %d: worker %d was refused an ID from a block of %d", round, i, workers)
			}
			if seen[ids[i]] {
				t.Fatalf("round %d: ID %d was handed out twice", round, ids[i])
			}
			seen[ids[i]] = true
		}
		if got := a.Issued(); got != workers {
			t.Fatalf("round %d: Issued() = %d, want %d", round, got, workers)
		}
	}
}
