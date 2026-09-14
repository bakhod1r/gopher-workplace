package metricswindow

import (
	"reflect"
	"runtime"
	"sync"
	"testing"
)

func TestRecent(t *testing.T) {
	cases := []struct {
		name   string
		size   int
		record []int64
		want   []int64
	}{
		{"partial_window", 3, []int64{1, 2}, []int64{1, 2}},
		{"full_window", 2, []int64{1, 2}, []int64{1, 2}},
		{"evicts_oldest", 2, []int64{1, 2, 3}, []int64{2, 3}},
		{"size_one", 1, []int64{1, 2, 3}, []int64{3}},
		{"size_zero_means_one", 0, []int64{7}, []int64{7}},
		{"empty_window", 3, nil, []int64{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := NewWindow(tc.size)
			for _, s := range tc.record {
				w.Record(s)
			}
			if got := w.Recent(); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Recent() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRecentReturnsACopy(t *testing.T) {
	w := NewWindow(3)
	w.Record(1)
	w.Record(2)

	got := w.Recent()
	got[0] = 99

	if again := w.Recent(); again[0] != 1 {
		t.Errorf("Recent() = %v after mutating an earlier copy, want the window unchanged", again)
	}
}

// TestEstimatorReadsWhileRequestsRecord is the pressure test: 100_000 samples
// across every core while the estimator keeps reading the window. Every read
// must be a consistent snapshot and the run must be race-free.
func TestEstimatorReadsWhileRequestsRecord(t *testing.T) {
	const samples = 100_000

	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}
	perWorker := samples / workers

	w := NewWindow(64)
	start := make(chan struct{})
	stop := make(chan struct{})

	var writers, estimator sync.WaitGroup

	estimator.Add(1)
	go func() {
		defer estimator.Done()
		<-start
		for {
			select {
			case <-stop:
				return
			default:
			}
			for _, s := range w.Recent() {
				if s <= 0 {
					t.Errorf("Recent() returned sample %d, want every sample positive", s)
					return
				}
			}
		}
	}()

	writers.Add(workers)
	for wk := 0; wk < workers; wk++ {
		go func() {
			defer writers.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				w.Record(int64(i%1000) + 1)
			}
		}()
	}

	close(start)
	writers.Wait()
	close(stop)
	estimator.Wait()

	if got := len(w.Recent()); got != 64 {
		t.Fatalf("window holds %d samples, want 64", got)
	}
}
