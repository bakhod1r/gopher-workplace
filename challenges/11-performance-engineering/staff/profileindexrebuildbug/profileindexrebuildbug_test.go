package profileindexrebuildbug

import (
	"strconv"
	"testing"
)

func TestLookupFindsInsertedSymbols(t *testing.T) {
	ix := LoadAll([]string{"main", "runtime.mallocgc", "net/http.serve"})
	if i, ok := ix.Lookup("runtime.mallocgc"); !ok || i != 1 {
		t.Errorf("Lookup = %d, %v, want 1, true", i, ok)
	}
	if _, ok := ix.Lookup("absent"); ok {
		t.Errorf("Lookup of an absent symbol reported ok")
	}
}

func TestDuplicateKeepsFirstPosition(t *testing.T) {
	ix := LoadAll([]string{"a", "b", "a"})
	if ix.Len() != 2 {
		t.Errorf("Len = %d, want 2", ix.Len())
	}
	if i, _ := ix.Lookup("a"); i != 0 {
		t.Errorf("Lookup(a) = %d, want 0", i)
	}
}

func TestEmptyIndex(t *testing.T) {
	ix := NewIndex()
	if ix.Len() != 0 || ix.Steps != 0 {
		t.Errorf("Len=%d Steps=%d, want 0 and 0", ix.Len(), ix.Steps)
	}
}

func TestStepsPerInsertIsConstant(t *testing.T) {
	ix := NewIndex()
	ix.Insert("a")
	after1 := ix.Steps
	ix.Insert("b")
	after2 := ix.Steps
	if after2-after1 > 1 {
		t.Errorf("second Insert did %d steps, want 1 — the index was rebuilt instead of updated", after2-after1)
	}
}

// Staff dial: a bulk load of 5000 symbols must stay linear. An index that is
// rebuilt per insert does ~n^2/2 map writes.
func TestBulkLoadIsLinear(t *testing.T) {
	const n = 5000
	names := make([]string, n)
	for i := range names {
		names[i] = "sym" + strconv.Itoa(i)
	}

	ix := LoadAll(names)
	if ix.Len() != n {
		t.Fatalf("Len = %d, want %d", ix.Len(), n)
	}
	if i, ok := ix.Lookup("sym4999"); !ok || i != n-1 {
		t.Fatalf("Lookup(sym4999) = %d, %v, want %d, true", i, ok, n-1)
	}
	if ix.Steps > 4*n {
		t.Errorf("Steps = %d for n = %d, want under %d — the load is quadratic in the number of symbols", ix.Steps, n, 4*n)
	}
}
