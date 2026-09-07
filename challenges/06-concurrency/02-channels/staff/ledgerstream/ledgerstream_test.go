package ledgerstream

import (
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"
)

func build(i int) (string, int64) {
	return "acct-" + strconv.Itoa(i), int64(i) * 100
}

// waitGoroutines fails if the goroutine count does not fall back within a
// bounded window — a leak is reported, never waited on.
func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d", runtime.NumGoroutine(), limit)
}

func TestStreamEntries(t *testing.T) {
	cases := []struct {
		name string
		n    int
		buf  int
	}{
		{"single_unbuffered", 1, 0},
		{"few_unbuffered", 4, 0},
		{"few_buffered", 4, 8},
		{"none", 0, 0},
		{"many_unbuffered", 500, 0},
		{"many_buffered", 500, 64},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			ch := make(chan *Entry, tc.buf)
			go StreamEntries(ch, tc.n, build)
			got := CollectEntries(ch)

			if len(got) != tc.n {
				t.Fatalf("received %d entries, want %d", len(got), tc.n)
			}
			for i, e := range got {
				if e == nil {
					t.Fatalf("entry %d is nil", i)
				}
				wantAccount, wantAmount := build(i)
				if e.Seq != int64(i+1) {
					t.Errorf("entry %d: Seq = %d, want %d", i, e.Seq, i+1)
				}
				if e.Account != wantAccount {
					t.Errorf("entry %d: Account = %q, want %q", i, e.Account, wantAccount)
				}
				if e.Amount != wantAmount {
					t.Errorf("entry %d: Amount = %d, want %d", i, e.Amount, wantAmount)
				}
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestEntriesAreDistinct is the direct statement of the ownership contract: the
// receiver holds every pointer it was handed, and no two of them may be the
// same object.
func TestEntriesAreDistinct(t *testing.T) {
	const n = 256
	ch := make(chan *Entry)
	go StreamEntries(ch, n, build)
	got := CollectEntries(ch)

	if len(got) != n {
		t.Fatalf("received %d entries, want %d", len(got), n)
	}
	seen := make(map[*Entry]int, n)
	for i, e := range got {
		if prev, dup := seen[e]; dup {
			t.Fatalf("entries %d and %d are the same object — the sender is reusing one Entry", prev, i)
		}
		seen[e] = i
	}
}

// TestConcurrentReaderSeesSentValues has the consumer read each entry's fields
// while the producer is still streaming. Any reuse of the sent object is both a
// wrong value and a data race the detector will report.
func TestConcurrentReaderSeesSentValues(t *testing.T) {
	const n = 20_000
	ch := make(chan *Entry, 128)
	go StreamEntries(ch, n, build)

	count := 0
	for e := range ch {
		wantAccount, wantAmount := build(count)
		if e.Seq != int64(count+1) || e.Account != wantAccount || e.Amount != wantAmount {
			t.Fatalf("entry %d = %+v, want Seq %d Account %q Amount %d",
				count, *e, count+1, wantAccount, wantAmount)
		}
		count++
	}
	if count != n {
		t.Fatalf("received %d entries, want %d", count, n)
	}
}

// TestScaleAndGoroutineCeiling pushes 100k entries through a small buffer with
// a bounded number of goroutines.
func TestScaleAndGoroutineCeiling(t *testing.T) {
	const n = 100_000
	base := runtime.NumGoroutine()
	ch := make(chan *Entry, 256)

	var wg sync.WaitGroup
	wg.Add(1)
	var sum int64
	var peak int
	go func() {
		defer wg.Done()
		i := 0
		for e := range ch {
			if e.Seq != int64(i+1) {
				t.Errorf("entry %d: Seq = %d, want %d", i, e.Seq, i+1)
				return
			}
			sum += e.Amount
			if i%4096 == 0 {
				if g := runtime.NumGoroutine(); g > peak {
					peak = g
				}
			}
			i++
		}
		if i != n {
			t.Errorf("received %d entries, want %d", i, n)
		}
	}()

	StreamEntries(ch, n, build)
	wg.Wait()

	var want int64
	for i := 0; i < n; i++ {
		_, amt := build(i)
		want += amt
	}
	if sum != want {
		t.Errorf("amount total = %d, want %d", sum, want)
	}
	if limit := base + 4; peak > limit {
		t.Errorf("peak goroutines = %d, want <= %d — streaming must not spawn per entry", peak, limit)
	}
	waitGoroutines(t, base+2)
}

// TestAllocationBudget grades the cost per message: one Entry each, and nothing
// else on the hot path.
func TestAllocationBudget(t *testing.T) {
	const n = 1000
	avg := testing.AllocsPerRun(20, func() {
		ch := make(chan *Entry, 64)
		done := make(chan struct{})
		go func() {
			for range ch {
			}
			close(done)
		}()
		StreamEntries(ch, n, build)
		<-done
	})
	// n entries, plus the account string each build() call formats, plus the
	// channel and closure overhead. A copy per message would blow through this.
	if limit := float64(3*n + 64); avg > limit {
		t.Errorf("%.0f allocations per run, want <= %.0f", avg, limit)
	}
}
