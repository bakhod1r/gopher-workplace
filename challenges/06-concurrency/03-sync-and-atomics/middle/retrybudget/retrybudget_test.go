package retrybudget

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestBudgetAllowRetry(t *testing.T) {
	cases := []struct {
		name        string
		ratio       int64
		minRetries  int64
		requests    int
		retries     int
		wantLast    bool
		wantGranted int64
	}{
		{"floor_allows_first", 0, 1, 0, 1, true, 1},
		{"floor_exhausted", 0, 1, 0, 2, false, 1},
		{"no_floor_no_traffic", 10, 0, 0, 1, false, 0},
		{"ratio_rounds_down", 10, 0, 9, 1, false, 0},
		{"ratio_grants_one", 10, 0, 10, 1, true, 1},
		{"ratio_grants_ten", 10, 0, 100, 10, true, 10},
		{"ratio_eleventh_denied", 10, 0, 100, 11, false, 10},
		{"floor_plus_ratio", 10, 3, 100, 13, true, 13},
		{"floor_plus_ratio_exceeded", 10, 3, 100, 14, false, 13},
		{"negative_ratio_clamped", -5, 2, 100, 3, false, 2},
		{"full_ratio", 100, 0, 7, 7, true, 7},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := NewBudget(tc.ratio, tc.minRetries)
			for i := 0; i < tc.requests; i++ {
				b.Request()
			}
			var ok bool
			for i := 0; i < tc.retries; i++ {
				ok = b.AllowRetry()
			}
			if tc.retries > 0 && ok != tc.wantLast {
				t.Errorf("last AllowRetry() = %v, want %v", ok, tc.wantLast)
			}
			if got := b.Retries(); got != tc.wantGranted {
				t.Errorf("Retries() = %d, want %d", got, tc.wantGranted)
			}
			if got := b.Allowed(); got != tc.wantGranted {
				t.Errorf("Allowed() = %d, want %d", got, tc.wantGranted)
			}
			if got, want := b.Denied(), int64(tc.retries)-tc.wantGranted; got != want {
				t.Errorf("Denied() = %d, want %d", got, want)
			}
			if got := b.Requests(); got != int64(tc.requests) {
				t.Errorf("Requests() = %d, want %d", got, tc.requests)
			}
		})
	}
}

func TestBudgetRoll(t *testing.T) {
	b := NewBudget(10, 2)
	for i := 0; i < 100; i++ {
		b.Request()
	}
	for i := 0; i < 12; i++ {
		if !b.AllowRetry() {
			t.Fatalf("AllowRetry() #%d = false, want true", i)
		}
	}
	if b.AllowRetry() {
		t.Error("AllowRetry() past the budget = true, want false")
	}

	if got := b.Roll(); got != 1 {
		t.Errorf("Roll() = %d, want 1", got)
	}
	if got := b.Requests(); got != 0 {
		t.Errorf("Requests() after Roll = %d, want 0", got)
	}
	if got := b.Retries(); got != 0 {
		t.Errorf("Retries() after Roll = %d, want 0", got)
	}
	// The floor is available again in the new window.
	if !b.AllowRetry() {
		t.Error("AllowRetry() in a fresh window = false, want true")
	}
	// Cumulative totals survive the roll.
	if got := b.Allowed(); got != 13 {
		t.Errorf("Allowed() = %d, want 13", got)
	}
	if got := b.Epoch(); got != 1 {
		t.Errorf("Epoch() = %d, want 1", got)
	}
}

// TestBudgetConcurrentRetries floods the budget with far more retry attempts
// than it can grant. The permitted count is fixed, so exactly that many must
// succeed however the goroutines interleave.
func TestBudgetConcurrentRetries(t *testing.T) {
	const requests, ratio, floor, workers = 200, 10, 5, 128
	b := NewBudget(ratio, floor)
	for i := 0; i < requests; i++ {
		b.Request()
	}
	want := int64(floor + requests*ratio/100) // 5 + 20 = 25

	var granted atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-start
			if b.AllowRetry() {
				granted.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()

	if got := granted.Load(); got != want {
		t.Errorf("%d retries were granted, want exactly %d", got, want)
	}
	if got := b.Retries(); got != want {
		t.Errorf("Retries() = %d, want %d", got, want)
	}
	if got, wantDenied := b.Denied(), int64(workers)-want; got != wantDenied {
		t.Errorf("Denied() = %d, want %d", got, wantDenied)
	}
}

// TestBudgetGrowsWithTraffic runs requests and retries together: the retries
// granted must never exceed what the requests recorded so far permit.
func TestBudgetGrowsWithTraffic(t *testing.T) {
	const callers, perCaller, ratio, floor = 32, 40, 50, 0
	b := NewBudget(ratio, floor)

	var granted atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(callers)
	for c := 0; c < callers; c++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perCaller; i++ {
				b.Request()
				if b.AllowRetry() {
					granted.Add(1)
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	total := int64(callers * perCaller)
	if got := b.Requests(); got != total {
		t.Errorf("Requests() = %d, want %d", got, total)
	}
	maxAllowed := floor + total*ratio/100
	if got := b.Retries(); got > maxAllowed {
		t.Errorf("Retries() = %d, exceeds the permitted %d", got, maxAllowed)
	}
	if got := granted.Load(); got != b.Retries() {
		t.Errorf("callers counted %d grants but Retries() = %d", got, b.Retries())
	}
	if got, want := b.Allowed()+b.Denied(), total; got != want {
		t.Errorf("Allowed() + Denied() = %d, want %d", got, want)
	}
}

// TestBudgetRollUnderLoad rolls the window while callers are deciding.
func TestBudgetRollUnderLoad(t *testing.T) {
	const workers, rolls = 24, 20
	b := NewBudget(50, 1)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers + 1)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 50; i++ {
				b.Request()
				b.AllowRetry()
			}
		}()
	}
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < rolls; i++ {
			b.Roll()
		}
	}()
	close(start)
	wg.Wait()

	if got := b.Epoch(); got != rolls {
		t.Errorf("Epoch() = %d, want %d", got, rolls)
	}
	if got, want := b.Allowed()+b.Denied(), int64(workers*50); got != want {
		t.Errorf("Allowed() + Denied() = %d, want %d", got, want)
	}
	if got := b.Retries(); got < 0 {
		t.Errorf("Retries() = %d, want >= 0", got)
	}
}
