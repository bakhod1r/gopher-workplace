package deferinloopbug

import "testing"

func TestProcessAllReturnsCount(t *testing.T) {
	tr := &Tracker{}
	if got := ProcessAll(tr, 5); got != 5 {
		t.Errorf("ProcessAll = %d, want 5", got)
	}
}

func TestOnlyOneResourceOpenAtATime(t *testing.T) {
	tr := &Tracker{}
	ProcessAll(tr, 100)
	if tr.Peak() != 1 {
		t.Errorf("peak open resources = %d, want 1 — every resource was held until the function returned", tr.Peak())
	}
}

func TestEverythingIsReleased(t *testing.T) {
	tr := &Tracker{}
	ProcessAll(tr, 10)
	if tr.OpenCount() != 0 {
		t.Errorf("open resources after ProcessAll = %d, want 0", tr.OpenCount())
	}
}

func TestZeroItems(t *testing.T) {
	tr := &Tracker{}
	if got := ProcessAll(tr, 0); got != 0 {
		t.Errorf("ProcessAll = %d, want 0", got)
	}
	if tr.Peak() != 0 {
		t.Errorf("peak = %d, want 0", tr.Peak())
	}
}

func TestSingleItem(t *testing.T) {
	tr := &Tracker{}
	ProcessAll(tr, 1)
	if tr.Peak() != 1 || tr.OpenCount() != 0 {
		t.Errorf("peak = %d, open = %d, want 1 and 0", tr.Peak(), tr.OpenCount())
	}
}
