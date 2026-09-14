package snapshotpair

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestSnapshotCountsSequentially(t *testing.T) {
	var s Stats

	if served, failed := s.Snapshot(); served != 0 || failed != 0 {
		t.Fatalf("Snapshot() = (%d, %d), want (0, 0)", served, failed)
	}

	s.Record(true)
	s.Record(false)
	s.Record(false)

	served, failed := s.Snapshot()
	if served != 3 || failed != 2 {
		t.Fatalf("Snapshot() = (%d, %d), want (3, 2)", served, failed)
	}
}

// TestSnapshotIsInternallyConsistent is the discriminator: failures pour in
// while the status page samples the pair. Every snapshot must be a state the
// service actually passed through — never more failures than requests.
func TestSnapshotIsInternallyConsistent(t *testing.T) {
	const writers, each = 8, 50_000

	base := runtime.NumGoroutine()

	var s Stats

	stop := make(chan struct{})
	var readWG sync.WaitGroup
	readWG.Add(1)
	go func() {
		defer readWG.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			served, failed := s.Snapshot()
			if failed > served {
				t.Errorf("Snapshot() = (%d, %d) — the status page would report an error "+
					"rate above 100%%", served, failed)
				return
			}
		}
	}()

	var writeWG sync.WaitGroup
	for i := 0; i < writers; i++ {
		writeWG.Add(1)
		go func() {
			defer writeWG.Done()
			for j := 0; j < each; j++ {
				s.Record(false)
			}
		}()
	}
	writeWG.Wait()
	close(stop)
	readWG.Wait()

	served, failed := s.Snapshot()
	if want := int64(writers * each); served != want || failed != want {
		t.Fatalf("Snapshot() = (%d, %d), want (%d, %d)", served, failed, want, want)
	}

	settle(t, "the workers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestSuccessesAndFailuresMix keeps the invariant under a mixed workload.
func TestSuccessesAndFailuresMix(t *testing.T) {
	const writers, each = 8, 20_000

	var s Stats

	stop := make(chan struct{})
	var readWG sync.WaitGroup
	readWG.Add(1)
	go func() {
		defer readWG.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			if served, failed := s.Snapshot(); failed > served {
				t.Errorf("Snapshot() = (%d, %d), want failed <= served", served, failed)
				return
			}
		}
	}()

	var writeWG sync.WaitGroup
	for i := 0; i < writers; i++ {
		writeWG.Add(1)
		go func() {
			defer writeWG.Done()
			for j := 0; j < each; j++ {
				s.Record(j%3 != 0)
			}
		}()
	}
	writeWG.Wait()
	close(stop)
	readWG.Wait()

	served, failed := s.Snapshot()
	if want := int64(writers * each); served != want {
		t.Fatalf("served = %d, want %d", served, want)
	}
	if want := int64(writers * ((each + 2) / 3)); failed != want {
		t.Fatalf("failed = %d, want %d", failed, want)
	}
}
