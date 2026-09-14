package tokenmint

import (
	"fmt"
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

func TestSnapshotReportsCurrentTokens(t *testing.T) {
	m := NewMint(3)

	got := m.Snapshot()
	if len(got) != 3 {
		t.Fatalf("Snapshot() has %d slots, want 3", len(got))
	}
	for i, tok := range got {
		if tok != "initial" {
			t.Fatalf("slot %d = %q, want %q", i, tok, "initial")
		}
	}

	m.Rotate(1, "rotated")
	if got := m.Snapshot()[1]; got != "rotated" {
		t.Fatalf("slot 1 = %q, want %q", got, "rotated")
	}
}

// TestSnapshotIsFrozen is the discriminator: the mint keeps rotating after the
// snapshot was taken, and the snapshot must not follow along.
func TestSnapshotIsFrozen(t *testing.T) {
	m := NewMint(4)

	before := m.Snapshot()

	m.Rotate(0, "later")
	m.Rotate(3, "later-still")

	for i, tok := range before {
		if tok != "initial" {
			t.Fatalf("the snapshot's slot %d changed to %q after it was taken — the "+
				"audit record follows the live state instead of describing an instant",
				i, tok)
		}
	}

	after := m.Snapshot()
	if after[0] != "later" || after[3] != "later-still" {
		t.Fatalf("a later Snapshot() = %v, want the rotated tokens", after)
	}
}

// TestSnapshotSurvivesConcurrentRotation applies the pressure: the audit job
// reads its snapshot while the mint rotates every slot continuously.
func TestSnapshotSurvivesConcurrentRotation(t *testing.T) {
	const slots, rotations = 16, 5_000

	base := runtime.NumGoroutine()

	m := NewMint(slots)
	snap := m.Snapshot()

	done := make(chan struct{})
	var wg sync.WaitGroup
	for slot := 0; slot < slots; slot++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < rotations; i++ {
				m.Rotate(slot, fmt.Sprintf("t%d-%d", slot, i))
			}
		}()
	}
	go func() {
		wg.Wait()
		close(done)
	}()

	// The audit job walks its snapshot while the rotations run.
	for pass := 0; pass < 200; pass++ {
		for i, tok := range snap {
			if tok != "initial" {
				t.Fatalf("slot %d of the snapshot became %q while the audit job was "+
					"writing it out", i, tok)
			}
		}
	}

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("the rotations never finished")
	}

	final := m.Snapshot()
	for i, tok := range final {
		if want := fmt.Sprintf("t%d-%d", i, rotations-1); tok != want {
			t.Fatalf("slot %d = %q, want %q", i, tok, want)
		}
	}

	settle(t, "the rotators to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
