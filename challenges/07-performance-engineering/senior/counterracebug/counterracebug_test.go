package counterracebug

import "testing"

func TestAddAndSnapshot(t *testing.T) {
	c := New()
	c.Add("hits", 2)
	if got := c.Snapshot()["hits"]; got != 2 {
		t.Errorf("Snapshot[hits] = %d, want 2", got)
	}
}

func TestSnapshotIsFrozen(t *testing.T) {
	c := New()
	c.Add("hits", 1)
	snap := c.Snapshot()
	c.Add("hits", 99)
	if got := snap["hits"]; got != 1 {
		t.Errorf("snapshot[hits] = %d, want 1 — the snapshot is the live map", got)
	}
	if got := Total(snap); got != 1 {
		t.Errorf("Total(snapshot) = %d, want 1", got)
	}
}

func TestSnapshotIsIndependentOfNewKeys(t *testing.T) {
	c := New()
	c.Add("a", 1)
	snap := c.Snapshot()
	c.Add("b", 1)
	if _, ok := snap["b"]; ok {
		t.Error("snapshot gained a key added after it was taken")
	}
}

func TestMutatingTheSnapshotDoesNotAffectTheCounters(t *testing.T) {
	c := New()
	c.Add("a", 1)
	snap := c.Snapshot()
	snap["a"] = 1000
	if got := c.Snapshot()["a"]; got != 1 {
		t.Errorf("Snapshot[a] = %d, want 1 — the caller's map is the shared one", got)
	}
}

func TestConcurrentAddsAreExact(t *testing.T) {
	if got := AddConcurrently(8, "hits", 5000); got != 40000 {
		t.Errorf("AddConcurrently = %d, want 40000", got)
	}
}

func TestEmptySnapshot(t *testing.T) {
	if got := New().Snapshot(); len(got) != 0 {
		t.Errorf("Snapshot = %v, want empty", got)
	}
}
