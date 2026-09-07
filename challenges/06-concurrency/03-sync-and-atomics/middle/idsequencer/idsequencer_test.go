package idsequencer

import (
	"sync"
	"testing"
)

func TestSequencerNext(t *testing.T) {
	cases := []struct {
		name          string
		start         uint64
		limit         uint64
		calls         int
		wantLastID    uint64
		wantLastOK    bool
		wantIssued    uint64
		wantRemaining uint64
	}{
		{"first_id", 0, 100, 1, 1, true, 1, 99},
		{"third_id", 0, 100, 3, 3, true, 3, 97},
		{"offset_start", 500, 600, 1, 501, true, 1, 99},
		{"exhausts_exactly", 0, 3, 3, 3, true, 3, 0},
		{"one_past_the_end", 0, 3, 4, 0, false, 3, 0},
		{"empty_lease", 10, 10, 1, 0, false, 0, 0},
		{"inverted_lease_clamped", 50, 10, 1, 0, false, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSequencer(tc.start, tc.limit)
			var id uint64
			var ok bool
			for i := 0; i < tc.calls; i++ {
				id, ok = s.Next()
			}
			if id != tc.wantLastID || ok != tc.wantLastOK {
				t.Errorf("last Next() = %d, %v; want %d, %v", id, ok, tc.wantLastID, tc.wantLastOK)
			}
			if got := s.Issued(); got != tc.wantIssued {
				t.Errorf("Issued() = %d, want %d", got, tc.wantIssued)
			}
			if got := s.Remaining(); got != tc.wantRemaining {
				t.Errorf("Remaining() = %d, want %d", got, tc.wantRemaining)
			}
		})
	}
}

func TestSequencerReserve(t *testing.T) {
	cases := []struct {
		name      string
		start     uint64
		limit     uint64
		blocks    []uint64
		wantFrom  uint64
		wantTo    uint64
		wantOK    bool
		wantIssue uint64
	}{
		{"single_block", 0, 100, []uint64{10}, 1, 10, true, 10},
		{"two_blocks", 0, 100, []uint64{10, 5}, 11, 15, true, 15},
		{"block_of_one", 0, 100, []uint64{1}, 1, 1, true, 1},
		{"exactly_the_rest", 0, 10, []uint64{10}, 1, 10, true, 10},
		{"too_large", 0, 5, []uint64{10}, 0, 0, false, 0},
		{"zero_block", 0, 100, []uint64{0}, 0, 0, false, 0},
		{"partial_never_granted", 0, 10, []uint64{8, 5}, 0, 0, false, 8},
		{"offset_start", 1000, 1100, []uint64{4}, 1001, 1004, true, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSequencer(tc.start, tc.limit)
			var from, to uint64
			var ok bool
			for _, n := range tc.blocks {
				from, to, ok = s.Reserve(n)
			}
			if from != tc.wantFrom || to != tc.wantTo || ok != tc.wantOK {
				t.Errorf("last Reserve = %d, %d, %v; want %d, %d, %v",
					from, to, ok, tc.wantFrom, tc.wantTo, tc.wantOK)
			}
			if got := s.Issued(); got != tc.wantIssue {
				t.Errorf("Issued() = %d, want %d", got, tc.wantIssue)
			}
		})
	}
}

// TestSequencerNeverExceedsLease races far more goroutines than there are ids.
// Exactly limit of them may succeed, and the ids must be 1..limit with no
// duplicates and no gaps.
func TestSequencerNeverExceedsLease(t *testing.T) {
	const limit, workers = 40, 128
	s := NewSequencer(0, limit)

	start := make(chan struct{})
	got := make([]uint64, workers)
	oks := make([]bool, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			got[i], oks[i] = s.Next()
		}(i)
	}
	close(start)
	wg.Wait()

	seen := make(map[uint64]int)
	granted := 0
	for i, ok := range oks {
		if !ok {
			if got[i] != 0 {
				t.Errorf("worker %d was refused but returned id %d, want 0", i, got[i])
			}
			continue
		}
		granted++
		if got[i] < 1 || got[i] > limit {
			t.Errorf("worker %d got id %d, outside the lease 1..%d", i, got[i], limit)
		}
		seen[got[i]]++
	}
	if granted != limit {
		t.Errorf("%d goroutines got an id, want exactly %d", granted, limit)
	}
	for id, n := range seen {
		if n != 1 {
			t.Errorf("id %d was handed out %d times, want 1", id, n)
		}
	}
	for id := uint64(1); id <= limit; id++ {
		if seen[id] == 0 {
			t.Errorf("id %d was never handed out", id)
		}
	}
	if got := s.Remaining(); got != 0 {
		t.Errorf("Remaining() = %d, want 0", got)
	}
}

// TestSequencerConcurrentBlocks races block reservations; the granted ranges
// must tile the lease without overlapping.
func TestSequencerConcurrentBlocks(t *testing.T) {
	const limit, workers, block = 100, 64, 4
	s := NewSequencer(0, limit)

	type span struct{ from, to uint64 }
	spans := make([]span, workers)
	oks := make([]bool, workers)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			from, to, ok := s.Reserve(block)
			spans[i], oks[i] = span{from, to}, ok
		}(i)
	}
	close(start)
	wg.Wait()

	owner := make(map[uint64]int)
	granted := 0
	for i, ok := range oks {
		if !ok {
			continue
		}
		granted++
		sp := spans[i]
		if sp.to-sp.from+1 != block {
			t.Errorf("worker %d got %d..%d, want a block of %d", i, sp.from, sp.to, block)
		}
		for id := sp.from; id <= sp.to; id++ {
			if prev, dup := owner[id]; dup {
				t.Errorf("id %d granted to both worker %d and worker %d", id, prev, i)
			}
			owner[id] = i
		}
	}
	if want := limit / block; granted != want {
		t.Errorf("%d blocks granted, want exactly %d", granted, want)
	}
	if got := len(owner); got != limit {
		t.Errorf("%d distinct ids granted, want %d", got, limit)
	}
	if got := s.Remaining(); got != 0 {
		t.Errorf("Remaining() = %d, want 0", got)
	}
}

// TestSequencerMixedNextAndReserve runs both paths against one lease.
func TestSequencerMixedNextAndReserve(t *testing.T) {
	const limit, workers = 200, 60
	s := NewSequencer(0, limit)

	var mu sync.Mutex
	owner := make(map[uint64]int)
	claim := func(worker int, from, to uint64) {
		mu.Lock()
		defer mu.Unlock()
		for id := from; id <= to; id++ {
			if prev, dup := owner[id]; dup {
				t.Errorf("id %d granted to worker %d and worker %d", id, prev, worker)
			}
			owner[id] = worker
		}
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			if i%2 == 0 {
				if id, ok := s.Next(); ok {
					claim(i, id, id)
				}
				return
			}
			if from, to, ok := s.Reserve(3); ok {
				claim(i, from, to)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if got := uint64(len(owner)); got != s.Issued() {
		t.Errorf("%d ids claimed but Issued() = %d", len(owner), s.Issued())
	}
	if s.Issued() > limit {
		t.Errorf("Issued() = %d, exceeds the lease %d", s.Issued(), limit)
	}
}
