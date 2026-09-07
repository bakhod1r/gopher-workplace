package rollingwindow

import (
	"sync"
	"testing"
)

func TestWindow(t *testing.T) {
	cases := []struct {
		name     string
		observes [][2]int64 // {bucket, n}
		resets   []int
		wantSum  int64
	}{
		{"empty_window", nil, nil, 0},
		{"single_bucket", [][2]int64{{0, 3}}, nil, 3},
		{"several_buckets", [][2]int64{{0, 3}, {1, 4}, {2, 5}}, nil, 12},
		{"bucket_wraps", [][2]int64{{0, 1}, {Buckets, 1}}, nil, 2},
		{"reset_clears_bucket", [][2]int64{{0, 3}, {1, 4}}, []int{0}, 4},
		{"reset_all", [][2]int64{{0, 3}, {1, 4}}, []int{0, 1}, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := NewWindow()
			for _, o := range tc.observes {
				w.Observe(int(o[0]), o[1])
			}
			for _, b := range tc.resets {
				w.Reset(b)
			}
			if got := w.Sum(); got != tc.wantSum {
				t.Fatalf("Sum() = %d, want %d", got, tc.wantSum)
			}
		})
	}
}

// TestLimiterSumsDuringTraffic is the regression test: the rate limiter sums
// the window on every request while other requests are still observing.
func TestLimiterSumsDuringTraffic(t *testing.T) {
	const (
		writers  = 16
		perWrite = 500
		readers  = 4
		reads    = 500
	)
	w := NewWindow()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(writers + readers)
	for i := 0; i < writers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			for j := 0; j < perWrite; j++ {
				w.Observe(j, 1)
			}
		}(i)
	}
	for i := 0; i < readers; i++ {
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < reads; j++ {
				if got := w.Sum(); got < 0 {
					t.Errorf("Sum() = %d, want >= 0", got)
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	if got, want := w.Sum(), int64(writers*perWrite); got != want {
		t.Errorf("Sum() = %d, want %d", got, want)
	}
}
