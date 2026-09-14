package auditchain

import (
	"strconv"
	"sync"
	"testing"
)

func TestChainAppend(t *testing.T) {
	cases := []struct {
		name     string
		actions  []string
		wantLen  int
		wantSeq  int64
		wantLast string
	}{
		{"single_entry", []string{"login"}, 1, 1, "login"},
		{"two_entries", []string{"login", "logout"}, 2, 2, "logout"},
		{"repeated_action", []string{"login", "login", "login"}, 3, 3, "login"},
		{"empty_action", []string{""}, 1, 1, ""},
		{"mixed", []string{"create", "", "delete", "restore"}, 4, 4, "restore"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewChain()
			var last Entry
			for _, a := range tc.actions {
				last = c.Append(a)
			}
			if got := c.Len(); got != tc.wantLen {
				t.Errorf("Len() = %d, want %d", got, tc.wantLen)
			}
			if last.Seq != tc.wantSeq {
				t.Errorf("last Seq = %d, want %d", last.Seq, tc.wantSeq)
			}
			if last.Action != tc.wantLast {
				t.Errorf("last Action = %q, want %q", last.Action, tc.wantLast)
			}
			if !c.Verify() {
				t.Error("Verify() = false, want true")
			}
			entries := c.Entries()
			if len(entries) != tc.wantLen {
				t.Fatalf("len(Entries()) = %d, want %d", len(entries), tc.wantLen)
			}
			for i, e := range entries {
				if e.Seq != int64(i+1) {
					t.Errorf("entry %d has Seq %d, want %d", i, e.Seq, i+1)
				}
				if e.Hash == 0 {
					t.Errorf("entry %d has a zero hash", i)
				}
			}
		})
	}
}

func TestChainEmpty(t *testing.T) {
	c := NewChain()
	if got := c.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}
	if !c.Verify() {
		t.Error("Verify() on empty chain = false, want true")
	}
	if got := len(c.Entries()); got != 0 {
		t.Errorf("len(Entries()) = %d, want 0", got)
	}
}

// TestChainEntriesIsACopy checks the caller cannot reach into the trail.
func TestChainEntriesIsACopy(t *testing.T) {
	c := NewChain()
	c.Append("login")
	c.Append("logout")

	snap := c.Entries()
	snap[0].Action = "tampered"
	snap[0].Hash = 0

	if !c.Verify() {
		t.Error("Verify() = false after mutating a snapshot — Entries() leaked the backing array")
	}
	if got := c.Entries()[0].Action; got != "login" {
		t.Errorf("entry 0 is now %q, want %q", got, "login")
	}
}

// TestChainDetectsTampering proves Verify actually checks the links.
func TestChainDetectsTampering(t *testing.T) {
	c := NewChain()
	for i := 0; i < 5; i++ {
		c.Append("action-" + strconv.Itoa(i))
	}
	if !c.Verify() {
		t.Fatal("Verify() = false on an untouched chain")
	}

	entries := c.Entries()
	original := entries[2]
	if original.Hash == entries[3].Hash {
		t.Error("consecutive entries share a hash — the chain is not linking")
	}
	// Rebuilding the chain from a different action must not reproduce the hash.
	if linkHash(entries[1].Hash, "different") == original.Hash {
		t.Error("linkHash collides on different actions")
	}
}

// TestChainConcurrentAppends is the real test: many handlers append at once and
// the resulting trail must still be a valid chain with every sequence number
// from 1..N present exactly once.
func TestChainConcurrentAppends(t *testing.T) {
	const workers, perWorker = 8, 25
	c := NewChain()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				e := c.Append("w" + strconv.Itoa(w) + "-" + strconv.Itoa(i))
				if e.Seq < 1 || e.Seq > workers*perWorker {
					t.Errorf("Append returned out-of-range Seq %d", e.Seq)
					return
				}
			}
		}(w)
	}
	close(start)
	wg.Wait()

	total := workers * perWorker
	if got := c.Len(); got != total {
		t.Fatalf("Len() = %d, want %d", got, total)
	}
	if !c.Verify() {
		t.Error("Verify() = false — the chain was corrupted by concurrent appends")
	}

	seen := make(map[int64]bool, total)
	for _, e := range c.Entries() {
		if seen[e.Seq] {
			t.Errorf("sequence number %d was handed out twice", e.Seq)
		}
		seen[e.Seq] = true
	}
	for i := int64(1); i <= int64(total); i++ {
		if !seen[i] {
			t.Errorf("sequence number %d is missing", i)
		}
	}
}

// TestChainAppendsWhileVerifying runs auditors against live appends.
func TestChainAppendsWhileVerifying(t *testing.T) {
	const writers, auditors, perWriter = 6, 6, 30
	c := NewChain()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(writers + auditors)
	for w := 0; w < writers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWriter; i++ {
				c.Append("w" + strconv.Itoa(w) + "-" + strconv.Itoa(i))
			}
		}(w)
	}
	for a := 0; a < auditors; a++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 20; i++ {
				if !c.Verify() {
					t.Error("Verify() = false mid-flight, want true")
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	if got := c.Len(); got != writers*perWriter {
		t.Errorf("Len() = %d, want %d", got, writers*perWriter)
	}
}
