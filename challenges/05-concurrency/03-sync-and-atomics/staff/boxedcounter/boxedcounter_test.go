package boxedcounter

import (
	"runtime"
	"sync"
	"testing"
)

func TestWatermark(t *testing.T) {
	cases := []struct {
		name string
		sets []int64
		want int64
	}{
		{"zero_value", nil, 0},
		{"single_set", []int64{42}, 42},
		{"newest_wins", []int64{1, 2, 3}, 3},
		{"set_zero", []int64{9, 0}, 0},
		{"large_offset", []int64{1 << 40}, 1 << 40},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var w Watermark
			for _, o := range tc.sets {
				w.Set(o)
			}
			if got := w.Get(); got != tc.want {
				t.Errorf("Get() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestSetIsAllocationFree is the budget: the watermark is updated once per
// appended record, so an allocation here is an allocation per record.
func TestSetIsAllocationFree(t *testing.T) {
	var w Watermark
	w.Set(1)

	offset := int64(1 << 20)
	if allocs := testing.AllocsPerRun(1000, func() {
		offset++
		w.Set(offset)
	}); allocs != 0 {
		t.Errorf("Set allocates %.1f times per call, want 0", allocs)
	}
}

func TestGetIsAllocationFree(t *testing.T) {
	var w Watermark
	w.Set(1 << 20)

	if allocs := testing.AllocsPerRun(1000, func() { _ = w.Get() }); allocs != 0 {
		t.Errorf("Get allocates %.1f times per call, want 0", allocs)
	}
}

// TestConcurrentSetsAndGets is the pressure test: 100_000 appends while the
// replication loop reads, race-free and monotonic from the writer's view.
func TestConcurrentSetsAndGets(t *testing.T) {
	const appends = 100_000

	readers := runtime.GOMAXPROCS(0)
	if readers < 2 {
		readers = 2
	}

	var w Watermark
	start := make(chan struct{})
	stop := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(readers)
	for r := 0; r < readers; r++ {
		go func() {
			defer wg.Done()
			<-start
			for {
				select {
				case <-stop:
					return
				default:
				}
				if got := w.Get(); got < 0 || got > appends {
					t.Errorf("Get() = %d, want an offset in [0, %d]", got, appends)
					return
				}
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for o := int64(1); o <= appends; o++ {
			w.Set(o)
		}
		close(stop)
	}()

	close(start)
	wg.Wait()

	if got := w.Get(); got != appends {
		t.Fatalf("Get() = %d, want %d", got, appends)
	}
}
