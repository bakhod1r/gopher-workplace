package scratchsharebug

import (
	"bytes"
	"testing"
)

func TestFormatSingle(t *testing.T) {
	f := &Formatter{}
	if got := f.Format(42); !bytes.Equal(got, []byte("42")) {
		t.Errorf("Format = %q, want %q", got, "42")
	}
}

func TestFormatAllEntriesAreIndependent(t *testing.T) {
	f := &Formatter{}
	got := f.FormatAll([]int{1, 2, 3})
	want := []string{"1", "2", "3"}
	for i := range want {
		if !bytes.Equal(got[i], []byte(want[i])) {
			t.Errorf("FormatAll[%d] = %q, want %q — every entry shares the scratch buffer", i, got[i], want[i])
		}
	}
}

func TestFormatAllVaryingWidths(t *testing.T) {
	f := &Formatter{}
	got := f.FormatAll([]int{100, 7})
	if !bytes.Equal(got[0], []byte("100")) {
		t.Errorf("FormatAll[0] = %q, want %q", got[0], "100")
	}
	if !bytes.Equal(got[1], []byte("7")) {
		t.Errorf("FormatAll[1] = %q, want %q", got[1], "7")
	}
}

func TestJoinAll(t *testing.T) {
	f := &Formatter{}
	if got := f.JoinAll([]int{1, 2, 3}, ','); got != "1,2,3" {
		t.Errorf("JoinAll = %q, want %q", got, "1,2,3")
	}
}

func TestFormatAllEmpty(t *testing.T) {
	f := &Formatter{}
	if got := f.FormatAll(nil); len(got) != 0 {
		t.Errorf("FormatAll(nil) = %v, want empty", got)
	}
}

func TestScratchIsStillReused(t *testing.T) {
	f := &Formatter{}
	f.FormatAll([]int{123456, 1})
	if cap(f.scratch) < 6 {
		t.Errorf("scratch capacity = %d, want the buffer to be kept and reused", cap(f.scratch))
	}
}
