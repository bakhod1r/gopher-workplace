package mapkeyallocbug

import (
	"strconv"
	"testing"
)

func TestLookupFindsSymbol(t *testing.T) {
	tab := NewTable([]string{"a", "b"})
	if i, ok := tab.Lookup([]byte("b")); i != 1 || !ok {
		t.Errorf("Lookup = %d, %v, want 1, true", i, ok)
	}
}

func TestLookupMissingSymbolIsRecorded(t *testing.T) {
	tab := NewTable([]string{"a"})
	if i, ok := tab.Lookup([]byte("zzz")); ok || i != 0 {
		t.Errorf("Lookup = %d, %v, want 0, false", i, ok)
	}
	tab.Lookup([]byte("zzz"))
	tab.Lookup([]byte("qqq"))
	if got := tab.Unknown(); got != 2 {
		t.Errorf("Unknown = %d, want 2 — distinct unrecognised names are still recorded", got)
	}
}

func TestLookupEmptyName(t *testing.T) {
	tab := NewTable([]string{""})
	if i, ok := tab.Lookup(nil); i != 0 || !ok {
		t.Errorf("Lookup = %d, %v, want 0, true", i, ok)
	}
}

func TestLookupDoesNotAllocate(t *testing.T) {
	names := make([]string, 1000)
	for i := range names {
		names[i] = "symbol" + strconv.Itoa(i)
	}
	tab := NewTable(names)
	probe := []byte("symbol500")
	if got := testing.AllocsPerRun(100, func() { tab.Lookup(probe) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — a lookup that hits must not copy the key onto the heap", got)
	}
}

func TestLookupDoesNotRetainTheBuffer(t *testing.T) {
	tab := NewTable([]string{"abc"})
	buf := []byte("abc")
	if _, ok := tab.Lookup(buf); !ok {
		t.Fatal("Lookup missed a known symbol")
	}
	copy(buf, "xyz")
	if _, ok := tab.Lookup([]byte("abc")); !ok {
		t.Errorf("the table changed when the caller's buffer did")
	}
}
