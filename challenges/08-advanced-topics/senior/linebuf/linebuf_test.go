package linebuf

import (
	"testing"
	"unsafe"
)

func TestLines(t *testing.T) {
	got := Lines(nil, []string{"a", "bc"})
	if string(got) != "a\nbc\n" {
		t.Errorf("Lines = %q, want %q", got, "a\nbc\n")
	}
}

func TestLinesAppendsToDst(t *testing.T) {
	got := Lines([]byte("head:"), []string{"x"})
	if string(got) != "head:x\n" {
		t.Errorf("Lines = %q, want %q: dst must be kept", got, "head:x\n")
	}
}

func TestLinesEmpty(t *testing.T) {
	if got := Lines(nil, nil); len(got) != 0 {
		t.Errorf("Lines(nil, nil) = %q, want empty", got)
	}
}

func TestLinesReusesCapacity(t *testing.T) {
	buf := make([]byte, 0, 256)
	rows := []string{"alpha", "beta", "gamma"}
	got := Lines(buf, rows)
	if unsafe.SliceData(got) != unsafe.SliceData(buf[:1]) {
		t.Error("a new array was allocated despite spare capacity in dst")
	}
	n := testing.AllocsPerRun(500, func() { Lines(buf, rows) })
	if n != 0 {
		t.Errorf("allocs = %v, want 0 when dst has room", n)
	}
}
