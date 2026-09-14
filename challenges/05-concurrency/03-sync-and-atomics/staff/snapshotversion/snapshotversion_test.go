package snapshotversion

import (
	"runtime"
	"strconv"
	"sync"
	"testing"
)

func TestRecord(t *testing.T) {
	cases := []struct {
		name    string
		records []string
		route   string
		want    int64
	}{
		{"single_error", []string{"/a"}, "/a", 1},
		{"repeated_errors", []string{"/a", "/a"}, "/a", 2},
		{"other_route", []string{"/a", "/b"}, "/b", 1},
		{"unrecorded_route", []string{"/a"}, "/z", 0},
		{"empty_registry", nil, "/a", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var r Registry
			for _, route := range tc.records {
				r.Record(route)
			}
			if got := r.Current().Counts[tc.route]; got != tc.want {
				t.Errorf("Counts[%q] = %d, want %d", tc.route, got, tc.want)
			}
		})
	}
}

func TestVersionAdvances(t *testing.T) {
	var r Registry
	for i := int64(1); i <= 3; i++ {
		r.Record("/a")
		if got := r.Current().Version; got != i {
			t.Errorf("Version = %d, want %d", got, i)
		}
	}
}

// TestPublishedSnapshotsAreImmutable is the memory-model requirement: a reader
// that holds a snapshot must keep seeing exactly what it published.
func TestPublishedSnapshotsAreImmutable(t *testing.T) {
	var r Registry
	r.Record("/a")

	held := r.Current()
	heldTotal := held.Total()
	heldVersion := held.Version

	for i := 0; i < 5; i++ {
		r.Record("/a")
	}

	if got := held.Total(); got != heldTotal {
		t.Errorf("a held snapshot's total changed from %d to %d: it was mutated after publication", heldTotal, got)
	}
	if got := held.Version; got != heldVersion {
		t.Errorf("a held snapshot's version changed from %d to %d", heldVersion, got)
	}
}

// TestConcurrentRecordsAndReaders is the pressure test: 100_000 errors across
// every core with lock-free readers walking the published snapshot throughout.
func TestConcurrentRecordsAndReaders(t *testing.T) {
	const errors = 100_000

	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}
	perWorker := errors / workers

	var r Registry
	start := make(chan struct{})
	stop := make(chan struct{})

	var writers, readers sync.WaitGroup

	readers.Add(1)
	go func() {
		defer readers.Done()
		<-start
		for {
			select {
			case <-stop:
				return
			default:
			}
			snap := r.Current()
			if snap.Total() < 0 {
				t.Error("snapshot total went negative")
				return
			}
		}
	}()

	writers.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer writers.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				r.Record("/route-" + strconv.Itoa(i%4))
			}
		}(w)
	}

	close(start)
	writers.Wait()
	close(stop)
	readers.Wait()

	final := r.Current()
	want := int64(workers * perWorker)
	if got := final.Total(); got != want {
		t.Fatalf("Total() = %d, want %d", got, want)
	}
	if final.Version != want {
		t.Fatalf("Version = %d, want %d", final.Version, want)
	}
}
