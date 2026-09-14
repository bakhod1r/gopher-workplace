package foldquadraticbug

import (
	"strconv"
	"testing"
)

func TestFoldsRepeatedKeys(t *testing.T) {
	f := FoldAll([]Folded{{"a;b", 10}, {"a;c", 4}, {"a;b", 5}})
	rows := f.Rows()
	if len(rows) != 2 {
		t.Fatalf("Rows = %v, want 2 rows", rows)
	}
	if rows[0] != (Folded{"a;b", 15}) || rows[1] != (Folded{"a;c", 4}) {
		t.Errorf("Rows = %v, want [{a;b 15} {a;c 4}]", rows)
	}
}

func TestPreservesFirstSeenOrder(t *testing.T) {
	f := FoldAll([]Folded{{"z", 1}, {"a", 1}, {"z", 1}})
	if f.Rows()[0].Key != "z" || f.Rows()[1].Key != "a" {
		t.Errorf("Rows = %v, want z before a", f.Rows())
	}
}

func TestTotalIsPreserved(t *testing.T) {
	f := FoldAll([]Folded{{"a", 1}, {"b", 2}, {"a", 3}, {"c", 4}})
	if f.Total() != 10 {
		t.Errorf("Total = %d, want 10", f.Total())
	}
}

func TestComparisonsAreLinearOnDistinctKeys(t *testing.T) {
	const n = 20000
	f := NewFolder()
	for i := 0; i < n; i++ {
		f.Add("frame"+strconv.Itoa(i), 1)
	}
	if f.Comparisons > 4*n {
		t.Errorf("Comparisons = %d for %d distinct samples, want at most %d — folding scans every accumulated row per sample", f.Comparisons, n, 4*n)
	}
}

func TestComparisonsAreLinearOnRepeatedKeys(t *testing.T) {
	const n, distinct = 20000, 4000
	f := NewFolder()
	for i := 0; i < n; i++ {
		f.Add("frame"+strconv.Itoa(i%distinct), 1)
	}
	if f.Total() != int64(n) {
		t.Fatalf("Total = %d, want %d", f.Total(), n)
	}
	if f.Comparisons > 4*n {
		t.Errorf("Comparisons = %d for %d samples over %d keys, want at most %d — the fold is quadratic in the number of rows", f.Comparisons, n, distinct, 4*n)
	}
}

func TestEmptyFolder(t *testing.T) {
	f := NewFolder()
	if len(f.Rows()) != 0 || f.Total() != 0 || f.Comparisons != 0 {
		t.Errorf("fresh folder is not empty: %v %d %d", f.Rows(), f.Total(), f.Comparisons)
	}
}
