package deferinloopbug

import "testing"

func TestProcessAllHoldsOneAtATime(t *testing.T) {
	tr := &Tracker{}
	if got := ProcessAll(tr, []string{"a", "b", "c"}); got != 3 {
		t.Errorf("ProcessAll = %d, want 3", got)
	}
	if tr.Peak() != 1 {
		t.Errorf("Peak = %d, want 1 — the resource must be released before the next item", tr.Peak())
	}
}

func TestProcessAllReleasesEverything(t *testing.T) {
	tr := &Tracker{}
	ProcessAll(tr, []string{"a", "b"})
	if tr.Live() != 0 {
		t.Errorf("Live = %d, want 0", tr.Live())
	}
}

func TestProcessAllReleasesOnEarlyContinue(t *testing.T) {
	tr := &Tracker{}
	if got := ProcessAll(tr, []string{"", "a", ""}); got != 1 {
		t.Errorf("ProcessAll = %d, want 1", got)
	}
	if tr.Peak() != 1 || tr.Live() != 0 {
		t.Errorf("Peak = %d, Live = %d, want 1 and 0 — the skipped items must release too", tr.Peak(), tr.Live())
	}
}

func TestProcessAllLongRun(t *testing.T) {
	tr := &Tracker{}
	items := make([]string, 1000)
	for i := range items {
		items[i] = "x"
	}
	ProcessAll(tr, items)
	if tr.Peak() != 1 {
		t.Errorf("Peak = %d, want 1 — the peak must not grow with the number of items", tr.Peak())
	}
}

func TestProcessAllNoItems(t *testing.T) {
	tr := &Tracker{}
	if got := ProcessAll(tr, nil); got != 0 {
		t.Errorf("ProcessAll = %d, want 0", got)
	}
	if tr.Peak() != 0 {
		t.Errorf("Peak = %d, want 0", tr.Peak())
	}
}
