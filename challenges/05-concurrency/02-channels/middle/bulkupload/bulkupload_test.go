package bulkupload

import (
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"
)

func TestUploadParts(t *testing.T) {
	always := func(string) bool { return true }
	never := func(string) bool { return false }
	failOne := func(bad string) func(string) bool {
		return func(p string) bool { return p != bad }
	}

	cases := []struct {
		name     string
		parts    []string
		inFlight int
		upload   func(string) bool
		want     []string
	}{
		{"one_failure", []string{"p1", "p2", "p3"}, 2, failOne("p2"), []string{"p2"}},
		{"all_succeed", []string{"p1"}, 9, always, nil},
		{"all_fail_keep_order", []string{"p1", "p2", "p3"}, 3, never, []string{"p1", "p2", "p3"}},
		{"zero_in_flight_means_one", []string{"p1", "p2"}, 0, failOne("p1"), []string{"p1"}},
		{"negative_in_flight_means_one", []string{"p1"}, -3, never, []string{"p1"}},
		{"no_parts", nil, 4, never, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := UploadParts(tc.parts, tc.inFlight, tc.upload)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("UploadParts = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEveryPartIsUploadedOnce(t *testing.T) {
	parts := make([]string, 200)
	for i := range parts {
		parts[i] = "p" + strconv.Itoa(i)
	}
	var calls int64
	if got := UploadParts(parts, 8, func(string) bool {
		atomic.AddInt64(&calls, 1)
		return true
	}); got != nil {
		t.Errorf("failed = %v, want nil", got)
	}
	if calls != 200 {
		t.Errorf("upload called %d times, want 200", calls)
	}
}

func TestConcurrencyNeverExceedsInFlight(t *testing.T) {
	const limit = 3
	var live, peak int64

	parts := make([]string, 60)
	for i := range parts {
		parts[i] = "p" + strconv.Itoa(i)
	}

	UploadParts(parts, limit, func(string) bool {
		n := atomic.AddInt64(&live, 1)
		for {
			old := atomic.LoadInt64(&peak)
			if n <= old || atomic.CompareAndSwapInt64(&peak, old, n) {
				break
			}
		}
		atomic.AddInt64(&live, -1)
		return true
	})

	if peak > limit {
		t.Errorf("peak concurrency = %d, want at most %d", peak, limit)
	}
}

func TestUploadsRunInParallel(t *testing.T) {
	const limit = 4
	arrived := make(chan struct{}, limit)
	release := make(chan struct{})

	parts := []string{"p1", "p2", "p3", "p4"}
	done := make(chan []string, 1)
	go func() {
		done <- UploadParts(parts, limit, func(string) bool {
			arrived <- struct{}{}
			<-release
			return true
		})
	}()

	for i := 0; i < limit; i++ {
		<-arrived // all four must be open at once
	}
	close(release)

	if got := <-done; got != nil {
		t.Errorf("failed = %v, want nil", got)
	}
}
