package routetable

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func TestUpdateAndLookup(t *testing.T) {
	tbl := NewTable()

	if _, ok := tbl.Lookup("10.0.0.0/8"); ok {
		t.Fatal("a fresh table already knows a route")
	}

	tbl.Update("10.0.0.0/8", "hop-a")
	tbl.Update("192.168.0.0/16", "hop-b")

	if hop, ok := tbl.Lookup("10.0.0.0/8"); !ok || hop != "hop-a" {
		t.Fatalf("Lookup() = %q, %v, want \"hop-a\", true", hop, ok)
	}

	tbl.Update("10.0.0.0/8", "hop-c")
	if hop, _ := tbl.Lookup("10.0.0.0/8"); hop != "hop-c" {
		t.Fatalf("Lookup() = %q after re-announcement, want \"hop-c\"", hop)
	}

	if tbl.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", tbl.Len())
	}
}

func TestRemove(t *testing.T) {
	tbl := NewTable()
	tbl.Update("10.0.0.0/8", "hop-a")

	tbl.Remove("10.0.0.0/8")
	if _, ok := tbl.Lookup("10.0.0.0/8"); ok {
		t.Fatal("the withdrawn prefix is still routable")
	}

	tbl.Remove("never-announced")
	if tbl.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", tbl.Len())
	}
}

// TestSnapshotBelongsToTheCaller pins the ownership half of the contract: the
// returned map must be a copy in both directions.
func TestSnapshotBelongsToTheCaller(t *testing.T) {
	tbl := NewTable()
	tbl.Update("a", "hop-a")

	snap := tbl.Snapshot()
	if len(snap) != 1 || snap["a"] != "hop-a" {
		t.Fatalf("Snapshot() = %v, want map[a:hop-a]", snap)
	}

	// The caller edits its own copy.
	snap["a"] = "tampered"
	delete(snap, "a")
	snap["b"] = "hop-b"

	if hop, ok := tbl.Lookup("a"); !ok || hop != "hop-a" {
		t.Fatalf("Lookup(\"a\") = %q, %v after the caller edited its snapshot — "+
			"Snapshot handed out the table's own map", hop, ok)
	}
	if _, ok := tbl.Lookup("b"); ok {
		t.Fatal("a route the caller invented in its snapshot appeared in the table")
	}

	// Later control-plane writes must not reach the snapshot already taken.
	before := tbl.Snapshot()
	tbl.Update("c", "hop-c")
	if _, ok := before["c"]; ok {
		t.Fatal("a route installed after the snapshot appeared inside it")
	}
}

// TestConcurrentReadersAndWriters is the graded constraint: the control plane
// churns routes while the data plane reads and snapshots. Run with -race.
func TestConcurrentReadersAndWriters(t *testing.T) {
	const (
		writers  = 8
		readers  = 32
		prefixes = 64
		rounds   = 500
	)

	tbl := NewTable()
	for i := 0; i < prefixes; i++ {
		tbl.Update(fmt.Sprintf("p-%d", i), "hop-0")
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup

	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for r := 0; r < rounds; r++ {
				prefix := fmt.Sprintf("p-%d", (w*rounds+r)%prefixes)
				tbl.Update(prefix, fmt.Sprintf("hop-%d", r))
				if r%7 == 0 {
					tbl.Remove(prefix)
				}
			}
		}(w)
	}

	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func(r int) {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				tbl.Lookup(fmt.Sprintf("p-%d", r%prefixes))
				for prefix, hop := range tbl.Snapshot() {
					if prefix == "" || hop == "" {
						t.Errorf("snapshot holds an empty entry %q=%q", prefix, hop)
						return
					}
				}
			}
		}(r)
	}

	writersDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(writersDone)
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		close(stop)
	}()

	select {
	case <-writersDone:
	case <-time.After(waitLimit):
		t.Fatal("the table stalled — readers and writers are queueing behind each other")
	}
}
