package shardstats

import (
	"runtime"
	"sync"
	"testing"
	"unsafe"
)

func TestStats(t *testing.T) {
	cases := []struct {
		name      string
		shards    int
		records   []int
		wantTotal int64
	}{
		{"single_shard", 1, []int{0, 0, 0}, 3},
		{"two_shards", 2, []int{0, 1, 0}, 3},
		{"index_wraps", 2, []int{5, 4}, 2},
		{"zero_shards_means_one", 0, []int{0, 3}, 2},
		{"no_records", 4, nil, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewStats(tc.shards)
			for _, idx := range tc.records {
				s.Record(idx)
			}
			if got := s.Total(); got != tc.wantTotal {
				t.Errorf("Total() = %d, want %d", got, tc.wantTotal)
			}
		})
	}
}

func TestShardTallies(t *testing.T) {
	s := NewStats(3)
	s.Record(0)
	s.Record(1)
	s.Record(1)

	for idx, want := range map[int]int64{0: 1, 1: 2, 2: 0} {
		if got := s.Shard(idx); got != want {
			t.Errorf("Shard(%d) = %d, want %d", idx, got, want)
		}
	}
}

// TestShardsDoNotShareACacheLine is the whole point of sharding: two shards
// written by two cores must not live in the same cache line, or the sharding
// costs more than the single contended counter it replaced.
func TestShardsDoNotShareACacheLine(t *testing.T) {
	if size := unsafe.Sizeof(shard{}); size < CacheLine {
		t.Errorf("sizeof(shard) = %d bytes, want at least %d so neighbouring shards cannot share a line",
			size, CacheLine)
	}

	s := NewStats(4)
	first := uintptr(unsafe.Pointer(&s.shards[0]))
	second := uintptr(unsafe.Pointer(&s.shards[1]))
	if stride := second - first; stride < CacheLine {
		t.Errorf("neighbouring shards are %d bytes apart, want at least %d", stride, CacheLine)
	}
}

// TestConcurrentRecordsAreNotLost is the pressure test: 100_000 events spread
// across one shard per core.
func TestConcurrentRecordsAreNotLost(t *testing.T) {
	const events = 100_000

	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}
	perWorker := events / workers

	s := NewStats(workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				s.Record(w)
			}
		}(w)
	}
	close(start)
	wg.Wait()

	want := int64(workers * perWorker)
	if got := s.Total(); got != want {
		t.Fatalf("Total() = %d, want %d", got, want)
	}
	for w := 0; w < workers; w++ {
		if got := s.Shard(w); got != int64(perWorker) {
			t.Fatalf("Shard(%d) = %d, want %d", w, got, perWorker)
		}
	}
}

func TestRecordIsAllocationFree(t *testing.T) {
	s := NewStats(4)
	if allocs := testing.AllocsPerRun(1000, func() { s.Record(1) }); allocs != 0 {
		t.Errorf("Record allocates %.1f times per run, want 0", allocs)
	}
}
