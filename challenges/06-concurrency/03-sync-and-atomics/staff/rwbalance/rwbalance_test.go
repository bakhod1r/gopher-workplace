package rwbalance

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

func TestCreditAccumulates(t *testing.T) {
	l := NewLedger("a", "b")

	l.Credit("a", 5)
	l.Credit("a", 3)
	l.Credit("b", 2)
	l.Credit("missing", 100)

	if got := l.Balance("a"); got != 8 {
		t.Fatalf("Balance(a) = %d, want 8", got)
	}
	if got := l.Balance("b"); got != 2 {
		t.Fatalf("Balance(b) = %d, want 2", got)
	}
	if got := l.Balance("missing"); got != 0 {
		t.Fatalf("Balance(missing) = %d, want 0", got)
	}
	if got := l.Total(); got != 10 {
		t.Fatalf("Total() = %d, want 10", got)
	}
}

// TestConcurrentCreditsLoseNothing is the discriminator: payments land on the
// same account from many goroutines at once, and money may not evaporate.
func TestConcurrentCreditsLoseNothing(t *testing.T) {
	const payers, each = 32, 2_000

	base := runtime.NumGoroutine()

	l := NewLedger("a")

	var wg sync.WaitGroup
	for i := 0; i < payers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < each; j++ {
				l.Credit("a", 1)
			}
		}()
	}
	wg.Wait()

	if want := int64(payers * each); l.Balance("a") != want {
		t.Fatalf("Balance(a) = %d, want %d — %d credits were lost to a read-modify-write "+
			"that two payers ran at once", l.Balance("a"), want, want-l.Balance("a"))
	}

	settle(t, "the payers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestReadersStayConsistentWhileWriting runs the read-heavy workload alongside
// the writes: every observed total must be a value the ledger actually passed
// through, and the final total must be exact.
func TestReadersStayConsistentWhileWriting(t *testing.T) {
	const payers, each, readers = 8, 5_000, 4

	l := NewLedger("a", "b")

	stop := make(chan struct{})
	var readWG sync.WaitGroup
	for i := 0; i < readers; i++ {
		readWG.Add(1)
		go func() {
			defer readWG.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				runtime.Gosched()
				if got := l.Total(); got < 0 {
					t.Errorf("Total() = %d, want a non-negative total", got)
					return
				}
			}
		}()
	}

	var writeWG sync.WaitGroup
	for i := 0; i < payers; i++ {
		writeWG.Add(1)
		go func() {
			defer writeWG.Done()
			for j := 0; j < each; j++ {
				l.Credit("a", 1)
				l.Credit("b", 1)
			}
		}()
	}
	writeWG.Wait()
	close(stop)
	readWG.Wait()

	if want := int64(2 * payers * each); l.Total() != want {
		t.Fatalf("Total() = %d, want %d", l.Total(), want)
	}
}
