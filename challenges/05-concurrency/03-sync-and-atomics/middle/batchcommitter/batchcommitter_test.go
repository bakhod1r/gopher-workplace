package batchcommitter

import (
	"runtime"
	"strconv"
	"sync"
	"testing"
)

// sink records every batch a Committer flushes.
type sink struct {
	mu      sync.Mutex
	batches [][]string
}

func (s *sink) flush(batch []string) {
	cp := make([]string, len(batch))
	copy(cp, batch)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batches = append(s.batches, cp)
}

func (s *sink) records() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]int)
	for _, b := range s.batches {
		for _, r := range b {
			out[r]++
		}
	}
	return out
}

func (s *sink) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.batches)
}

func TestCommitterSequentialAdds(t *testing.T) {
	cases := []struct {
		name        string
		records     []string
		wantGen     int64
		wantBatches int64
		wantRecords int64
	}{
		{"one_record", []string{"r1"}, 1, 1, 1},
		{"two_records", []string{"r1", "r2"}, 2, 2, 2},
		{"three_records", []string{"r1", "r2", "r3"}, 3, 3, 3},
		{"duplicate_payloads", []string{"same", "same"}, 2, 2, 2},
		{"empty_payload", []string{""}, 1, 1, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var s sink
			c := NewCommitter(s.flush)
			var gen int64
			for _, r := range tc.records {
				gen = c.Add(r)
			}
			if gen != tc.wantGen {
				t.Errorf("last Add returned generation %d, want %d", gen, tc.wantGen)
			}
			if got := c.Batches(); got != tc.wantBatches {
				t.Errorf("Batches() = %d, want %d", got, tc.wantBatches)
			}
			if got := c.Records(); got != tc.wantRecords {
				t.Errorf("Records() = %d, want %d", got, tc.wantRecords)
			}
			if got := c.Pending(); got != 0 {
				t.Errorf("Pending() = %d, want 0", got)
			}
			if got := s.count(); got != int(tc.wantBatches) {
				t.Errorf("flush was called %d times, want %d", got, tc.wantBatches)
			}
		})
	}
}

// TestCommitterGroupsFollowers holds the first flush open while nine more
// writers queue up. Those nine must go out together in one single batch.
func TestCommitterGroupsFollowers(t *testing.T) {
	const followers = 9
	var s sink
	release := make(chan struct{})
	first := make(chan struct{})
	var once sync.Once

	c := NewCommitter(func(batch []string) {
		once.Do(func() {
			close(first)
			<-release
		})
		s.flush(batch)
	})

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		c.Add("leader")
	}()
	<-first // the leader is now inside flush, holding no lock

	wg.Add(followers)
	for i := 0; i < followers; i++ {
		go func(i int) {
			defer wg.Done()
			c.Add("f" + strconv.Itoa(i))
		}(i)
	}

	// Wait for all followers to have queued their record, without sleeping.
	for spins := 0; c.Pending() != followers; spins++ {
		if spins > 50_000_000 {
			t.Fatalf("followers never queued: Pending() = %d, want %d", c.Pending(), followers)
		}
		runtime.Gosched()
	}

	close(release)
	wg.Wait()

	if got := c.Batches(); got != 2 {
		t.Errorf("Batches() = %d, want 2 (one leader batch, one grouped batch)", got)
	}
	if got := c.Records(); got != followers+1 {
		t.Errorf("Records() = %d, want %d", got, followers+1)
	}
	if got := c.Pending(); got != 0 {
		t.Errorf("Pending() = %d, want 0", got)
	}
}

// TestCommitterConcurrent is the correctness test: every record is flushed
// exactly once, and Add never returns before its own record went out.
func TestCommitterConcurrent(t *testing.T) {
	const workers, perWorker = 16, 25
	var s sink
	c := NewCommitter(s.flush)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				id := "w" + strconv.Itoa(w) + "-" + strconv.Itoa(i)
				gen := c.Add(id)
				if gen < 1 {
					t.Errorf("Add(%q) returned generation %d, want >= 1", id, gen)
					return
				}
			}
		}(w)
	}
	close(start)
	wg.Wait()

	total := workers * perWorker
	if got := c.Records(); got != int64(total) {
		t.Errorf("Records() = %d, want %d", got, total)
	}
	if got := c.Pending(); got != 0 {
		t.Errorf("Pending() = %d, want 0", got)
	}
	batches := c.Batches()
	if batches < 1 || batches > int64(total) {
		t.Errorf("Batches() = %d, want between 1 and %d", batches, total)
	}
	if got := int64(s.count()); got != batches {
		t.Errorf("flush called %d times but Batches() = %d", got, batches)
	}

	seen := s.records()
	if len(seen) != total {
		t.Errorf("%d distinct records flushed, want %d", len(seen), total)
	}
	for w := 0; w < workers; w++ {
		for i := 0; i < perWorker; i++ {
			id := "w" + strconv.Itoa(w) + "-" + strconv.Itoa(i)
			if seen[id] != 1 {
				t.Errorf("record %q was flushed %d times, want 1", id, seen[id])
			}
		}
	}
}

// TestCommitterAddReturnsAfterOwnFlush checks the durability contract: once
// Add returns, the record is already in the sink.
func TestCommitterAddReturnsAfterOwnFlush(t *testing.T) {
	const workers = 24
	var s sink
	c := NewCommitter(s.flush)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			id := "rec-" + strconv.Itoa(w)
			<-start
			c.Add(id)
			if s.records()[id] != 1 {
				t.Errorf("Add(%q) returned before the record was flushed", id)
			}
		}(w)
	}
	close(start)
	wg.Wait()
}
