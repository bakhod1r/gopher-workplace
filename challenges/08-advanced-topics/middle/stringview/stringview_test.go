package stringview

import (
	"testing"
	"unsafe"
)

func TestView(t *testing.T) {
	b := []byte("hello")
	if got := View(b); got != "hello" {
		t.Errorf("View = %q, want %q", got, "hello")
	}
}

func TestViewEmpty(t *testing.T) {
	if got := View(nil); got != "" {
		t.Errorf("View(nil) = %q, want empty", got)
	}
	if got := View([]byte{}); got != "" {
		t.Errorf("View(empty) = %q, want empty", got)
	}
}

func TestViewSharesStorage(t *testing.T) {
	b := []byte("hello")
	s := View(b)
	if unsafe.StringData(s) != unsafe.SliceData(b) {
		t.Fatal("View copied; it must share b's array")
	}
	b[0] = 'j'
	if s != "jello" {
		t.Errorf("s = %q, want %q: the string must be a view", s, "jello")
	}
}

func TestViewNoAlloc(t *testing.T) {
	b := []byte("a longer payload than the small-string cases")
	if n := testing.AllocsPerRun(200, func() { _ = View(b) }); n != 0 {
		t.Errorf("allocs = %v, want 0: string(b) would copy", n)
	}
}
