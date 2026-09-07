package apikeyrevoker

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

type revocation struct {
	keyID string
	tick  int64
}

func TestRevokerRevoke(t *testing.T) {
	cases := []struct {
		name      string
		revoke    []revocation
		wantLast  bool
		query     string
		wantIs    bool
		wantTick  int64
		wantFound bool
		wantCount int64
	}{
		{"first_revocation", []revocation{{"k1", 7}}, true, "k1", true, 7, true, 1},
		{"unknown_key", []revocation{{"k1", 7}}, true, "k2", false, 0, false, 1},
		{"repeat_is_noop", []revocation{{"k1", 7}, {"k1", 9}}, false, "k1", true, 7, true, 1},
		{"two_keys", []revocation{{"k1", 7}, {"k2", 8}}, true, "k2", true, 8, true, 2},
		{"empty_id_rejected", []revocation{{"", 1}}, false, "", false, 0, false, 0},
		{"zero_tick", []revocation{{"k1", 0}}, true, "k1", true, 0, true, 1},
		{"negative_tick", []revocation{{"k1", -5}}, true, "k1", true, -5, true, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRevoker()
			var ok bool
			for _, rev := range tc.revoke {
				ok = r.Revoke(rev.keyID, rev.tick)
			}
			if ok != tc.wantLast {
				t.Errorf("last Revoke = %v, want %v", ok, tc.wantLast)
			}
			if got := r.IsRevoked(tc.query); got != tc.wantIs {
				t.Errorf("IsRevoked(%q) = %v, want %v", tc.query, got, tc.wantIs)
			}
			tick, found := r.RevokedAt(tc.query)
			if tick != tc.wantTick || found != tc.wantFound {
				t.Errorf("RevokedAt(%q) = %d, %v; want %d, %v", tc.query, tick, found, tc.wantTick, tc.wantFound)
			}
			if got := r.Count(); got != tc.wantCount {
				t.Errorf("Count() = %d, want %d", got, tc.wantCount)
			}
		})
	}
}

func TestRevokerEmptySetAnswersFalse(t *testing.T) {
	r := NewRevoker()
	for _, id := range []string{"", "k1", "a very long key id"} {
		if r.IsRevoked(id) {
			t.Errorf("IsRevoked(%q) on empty revoker = true, want false", id)
		}
	}
	if got := r.Count(); got != 0 {
		t.Errorf("Count() = %d, want 0", got)
	}
}

// TestRevokerConcurrentSameKey races many operators pulling the same key. Only
// one call may report that it did the revoking, and the recorded tick must be
// that same call's tick.
func TestRevokerConcurrentSameKey(t *testing.T) {
	const workers = 48
	r := NewRevoker()

	start := make(chan struct{})
	won := make([]bool, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			won[i] = r.Revoke("shared-key", int64(i))
		}(i)
	}
	close(start)
	wg.Wait()

	winner := -1
	winners := 0
	for i, w := range won {
		if w {
			winners++
			winner = i
		}
	}
	if winners != 1 {
		t.Fatalf("%d callers reported revoking the key, want exactly 1", winners)
	}
	if got := r.Count(); got != 1 {
		t.Errorf("Count() = %d, want 1", got)
	}
	tick, ok := r.RevokedAt("shared-key")
	if !ok || tick != int64(winner) {
		t.Errorf("RevokedAt = %d, %v; want %d, true", tick, ok, winner)
	}
}

// TestRevokerReadersAndWriters runs the hot read path against live revocations.
func TestRevokerReadersAndWriters(t *testing.T) {
	const writers, readers, perWriter = 8, 24, 20
	r := NewRevoker()

	start := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(writers)
	for w := 0; w < writers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWriter; i++ {
				id := "w" + strconv.Itoa(w) + "-" + strconv.Itoa(i)
				if !r.Revoke(id, int64(i)) {
					t.Errorf("Revoke(%q) = false, want true", id)
					return
				}
			}
		}(w)
	}

	var sawRevoked atomic.Int64
	wg.Add(readers)
	for c := 0; c < readers; c++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 50; i++ {
				if r.IsRevoked("w0-0") {
					sawRevoked.Add(1)
				}
				if r.IsRevoked("never-issued") {
					t.Error("IsRevoked(\"never-issued\") = true, want false")
					return
				}
			}
		}()
	}

	close(start)
	wg.Wait()

	if got, want := r.Count(), int64(writers*perWriter); got != want {
		t.Errorf("Count() = %d, want %d", got, want)
	}
	if !r.IsRevoked("w0-0") {
		t.Error("IsRevoked(\"w0-0\") after all writers finished = false, want true")
	}
}
