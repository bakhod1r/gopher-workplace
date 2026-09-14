package gcbudgetscalebug

import (
	"fmt"
	"testing"
	"time"
)

func TestHeadroomIsTheGrowthShare(t *testing.T) {
	if got := Headroom(1000, 100); got != 1000 {
		t.Errorf("Headroom = %d, want 1000", got)
	}
	if got := Headroom(1000, 50); got != 500 {
		t.Errorf("Headroom = %d, want 500", got)
	}
}

func TestBudgetSplitsTheHeadroom(t *testing.T) {
	if got := Budget(1000, 100, 10); got != 100 {
		t.Errorf("Budget = %d, want 100 — the headroom is 1000, split over 10 batches", got)
	}
	if got := Budget(1000, 50, 5); got != 100 {
		t.Errorf("Budget = %d, want 100 — the headroom is 500, split over 5 batches", got)
	}
}

func TestBudgetOfASingleBatchIsTheWholeHeadroom(t *testing.T) {
	if got := Budget(4096, 25, 1); got != Headroom(4096, 25) {
		t.Errorf("Budget = %d, want %d", got, Headroom(4096, 25))
	}
}

func TestBudgetOfNoBatches(t *testing.T) {
	if got := Budget(1000, 100, 0); got != 0 {
		t.Errorf("Budget = %d, want 0", got)
	}
	if got := Budget(0, 100, 4); got != 0 {
		t.Errorf("Budget = %d, want 0 — nothing live, nothing to spend", got)
	}
}

func TestBatchesRoundTrip(t *testing.T) {
	if got := Batches(1000, 100, 100); got != 10 {
		t.Errorf("Batches = %d, want 10", got)
	}
}

func TestBudgetNeverOverspendsTheHeadroom(t *testing.T) {
	lives := []int64{1 << 10, 1 << 20, 3 << 20, 1 << 30, 7 << 30}
	growths := []int{10, 25, 50, 100, 200, 400}
	done := make(chan string, 1)
	go func() {
		for _, live := range lives {
			for _, g := range growths {
				room := Headroom(live, g)
				for b := 1; b <= 4096; b++ {
					if spend := Budget(live, g, b) * int64(b); spend > room {
						done <- fmt.Sprintf("live=%d growth=%d%% batches=%d: the run spends %d bytes but the headroom is only %d",
							live, g, b, spend, room)
						return
					}
				}
			}
		}
		done <- ""
	}()
	select {
	case msg := <-done:
		if msg != "" {
			t.Errorf("%s", msg)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("the budget sweep did not finish in 3s")
	}
}

func TestBudgetAllocatesNothing(t *testing.T) {
	if got := testing.AllocsPerRun(50, func() { Budget(1<<30, 100, 64) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — the budget is arithmetic", got)
	}
}
