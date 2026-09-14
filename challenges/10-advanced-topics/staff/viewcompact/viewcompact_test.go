package viewcompact

import (
	"bytes"
	"testing"
)

func payloads(n, size int) [][]byte {
	out := make([][]byte, n)
	for i := range out {
		out[i] = bytes.Repeat([]byte{byte('a' + i%26)}, size)
	}
	return out
}

func keepFirstByte(want byte) func([]byte) bool {
	return func(b []byte) bool { return len(b) > 0 && b[0] == want }
}

func TestCompactKeepsOrder(t *testing.T) {
	rows := [][]byte{[]byte("aa"), []byte("bb"), []byte("ac")}
	got := Compact(rows, keepFirstByte('a'))
	if len(got) != 2 || !bytes.Equal(got[0], []byte("aa")) || !bytes.Equal(got[1], []byte("ac")) {
		t.Errorf("Compact = %q, want [aa ac]", got)
	}
}

func TestCompactReleasesDroppedPayloads(t *testing.T) {
	rows := payloads(8, 16)
	got := Compact(rows, keepFirstByte('a'))
	full := got[:cap(got)]
	for i := len(got); i < len(full); i++ {
		if full[i] != nil {
			t.Errorf("slot %d past the length still references a payload — a dropped row must be cleared", i)
		}
	}
}

func TestCompactKeepEverything(t *testing.T) {
	rows := payloads(5, 4)
	got := Compact(rows, func([]byte) bool { return true })
	if len(got) != 5 {
		t.Errorf("len = %d, want 5", len(got))
	}
}

func TestCompactDropEverything(t *testing.T) {
	rows := payloads(5, 4)
	got := Compact(rows, func([]byte) bool { return false })
	if len(got) != 0 {
		t.Fatalf("len = %d, want 0", len(got))
	}
	for i, r := range got[:cap(got)] {
		if r != nil {
			t.Errorf("slot %d still references a payload", i)
		}
	}
}

func TestCompactEmptyAndNilKeep(t *testing.T) {
	if got := Compact(nil, keepFirstByte('a')); len(got) != 0 {
		t.Errorf("Compact(nil) = %v, want empty", got)
	}
	rows := payloads(2, 2)
	if got := Compact(rows, nil); len(got) != 2 {
		t.Errorf("a nil keep must leave the rows alone, got %d", len(got))
	}
}

// TestCompactAllocatesNothing is the dial: compaction is in place.
func TestCompactAllocatesNothing(t *testing.T) {
	base := payloads(1024, 8)
	rows := make([][]byte, len(base))
	if got := testing.AllocsPerRun(50, func() {
		copy(rows, base)
		Compact(rows, keepFirstByte('a'))
	}); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — compaction must reuse the caller's array", got)
	}
}
