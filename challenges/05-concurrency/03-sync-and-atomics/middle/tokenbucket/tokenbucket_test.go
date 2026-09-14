package tokenbucket

import (
	"sync"
	"sync/atomic"
	"testing"
)

type call struct {
	cost, tick int64
}

func TestBucketAllow(t *testing.T) {
	cases := []struct {
		name       string
		capacity   int64
		perTick    int64
		calls      []call
		wantLast   bool
		wantTokens int64
	}{
		{"partial_spend", 10, 2, []call{{3, 0}}, true, 7},
		{"spend_everything", 10, 2, []call{{10, 0}}, true, 0},
		{"over_capacity_rejected", 10, 2, []call{{11, 0}}, false, 10},
		{"exhausted_then_rejected", 10, 2, []call{{10, 0}, {1, 0}}, false, 0},
		{"refill_after_one_tick", 10, 2, []call{{10, 0}, {1, 1}}, true, 1},
		{"refill_clamped_to_capacity", 10, 2, []call{{10, 0}, {1, 100}}, true, 9},
		{"zero_cost_rejected", 10, 2, []call{{0, 0}}, false, 10},
		{"negative_cost_rejected", 10, 2, []call{{-4, 0}}, false, 10},
		{"clock_going_backwards", 10, 2, []call{{5, 5}, {1, 1}}, true, 4},
		{"capacity_clamped", 0, 1, []call{{1, 0}}, true, 0},
		{"zero_rate_never_refills", 4, 0, []call{{4, 0}, {1, 99}}, false, 0},
		{"negative_rate_clamped", 4, -3, []call{{4, 0}, {1, 99}}, false, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := NewBucket(tc.capacity, tc.perTick)
			var ok bool
			for _, c := range tc.calls {
				ok = b.Allow(c.cost, c.tick)
			}
			if ok != tc.wantLast {
				t.Errorf("last Allow = %v, want %v", ok, tc.wantLast)
			}
			if got := b.Tokens(); got != tc.wantTokens {
				t.Errorf("Tokens() = %d, want %d", got, tc.wantTokens)
			}
		})
	}
}

// TestBucketBurstIsBounded races far more requests than the bucket can admit.
// With no refill in the window, exactly capacity of them may pass.
func TestBucketBurstIsBounded(t *testing.T) {
	const capacity, workers = 25, 100
	b := NewBucket(capacity, 0)

	var admitted atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-start
			if b.Allow(1, 0) {
				admitted.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()

	if got := admitted.Load(); got != capacity {
		t.Errorf("admitted %d requests, want exactly %d", got, capacity)
	}
	if got := b.Tokens(); got != 0 {
		t.Errorf("Tokens() = %d, want 0", got)
	}
}

// TestBucketRefillIsCountedOnce drains the bucket, then races a second burst
// at a later tick: the elapsed ticks must be credited once for the bucket,
// not once per goroutine.
func TestBucketRefillIsCountedOnce(t *testing.T) {
	const capacity, perTick, workers = 25, 2, 100
	b := NewBucket(capacity, perTick)

	for i := int64(0); i < capacity; i++ {
		if !b.Allow(1, 0) {
			t.Fatalf("drain Allow #%d = false, want true", i)
		}
	}

	var admitted atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-start
			if b.Allow(1, 3) {
				admitted.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()

	if want := int64(3 * perTick); admitted.Load() != want {
		t.Errorf("admitted %d requests after 3 ticks, want %d", admitted.Load(), want)
	}
	if got := b.Tokens(); got != 0 {
		t.Errorf("Tokens() = %d, want 0", got)
	}
}

// TestBucketVaryingCosts mixes request sizes; the total cost admitted can
// never exceed the capacity.
func TestBucketVaryingCosts(t *testing.T) {
	const capacity, workers = 60, 48
	b := NewBucket(capacity, 0)

	var spent atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			cost := int64(i%4 + 1)
			<-start
			if b.Allow(cost, 0) {
				spent.Add(cost)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if got := spent.Load(); got > capacity {
		t.Errorf("admitted cost %d, want <= %d", got, capacity)
	}
	if got := b.Tokens() + spent.Load(); got != capacity {
		t.Errorf("tokens left + spent = %d, want %d", got, capacity)
	}
	if got := b.Capacity(); got != capacity {
		t.Errorf("Capacity() = %d, want %d", got, capacity)
	}
}
