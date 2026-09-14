package profileindexrebuildbug

import (
	"strconv"
	"testing"
	"time"
)

func filled(n int) *Index {
	ix := NewIndex()
	for i := 0; i < n; i++ {
		ix.Add(Row{Name: "sym" + strconv.Itoa(i), Flat: int64(i)})
	}
	return ix
}

func TestLookupFindsRows(t *testing.T) {
	ix := filled(3)
	got, ok := ix.Lookup("sym1")
	if !ok || got != 1 {
		t.Errorf("Lookup(sym1) = %d, %v, want 1, true", got, ok)
	}
}

func TestLookupMissingName(t *testing.T) {
	ix := filled(3)
	if _, ok := ix.Lookup("nope"); ok {
		t.Error("Lookup(nope) reported a hit")
	}
}

func TestLookupSeesRowsAddedAfterAnEarlierLookup(t *testing.T) {
	ix := filled(2)
	ix.Lookup("sym0")
	ix.Add(Row{Name: "late", Flat: 42})
	got, ok := ix.Lookup("late")
	if !ok || got != 42 {
		t.Errorf("Lookup(late) = %d, %v, want 42, true — the index must pick up new rows", got, ok)
	}
}

func TestRepeatedLookupsBuildTheIndexOnce(t *testing.T) {
	ix := filled(100)
	for i := 0; i < 50; i++ {
		ix.Lookup("sym" + strconv.Itoa(i))
	}
	if ix.Rebuilds != 1 {
		t.Errorf("Rebuilds = %d, want 1 — an unchanged index must not be rebuilt per lookup", ix.Rebuilds)
	}
}

func TestLookupAfterAddRebuildsExactlyOnce(t *testing.T) {
	ix := filled(10)
	ix.Lookup("sym0")
	ix.Add(Row{Name: "extra", Flat: 7})
	ix.Lookup("extra")
	ix.Lookup("sym0")
	if ix.Rebuilds != 2 {
		t.Errorf("Rebuilds = %d, want 2 — one build, one rebuild after the mutation", ix.Rebuilds)
	}
}

func TestLookupScales(t *testing.T) {
	const n = 200000
	ix := filled(n)
	done := make(chan int64, 1)
	go func() {
		var sum int64
		for i := 0; i < n; i++ {
			v, _ := ix.Lookup("sym" + strconv.Itoa(i))
			sum += v
		}
		done <- sum
	}()
	select {
	case got := <-done:
		want := int64(n) * int64(n-1) / 2
		if got != want {
			t.Errorf("sum = %d, want %d", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("%d lookups over %d rows did not finish in 3s — lookup must not rebuild the index", n, n)
	}
}

func TestLookupDoesNotAllocate(t *testing.T) {
	ix := filled(1000)
	ix.Lookup("sym0")
	if got := testing.AllocsPerRun(100, func() { ix.Lookup("sym500") }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — a lookup on an unchanged index must allocate nothing", got)
	}
}
