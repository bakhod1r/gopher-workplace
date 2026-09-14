package viewretain

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestHeadReturnsTheRequestedPrefix(t *testing.T) {
	got := Head([]byte("hello world"), 5)
	if !bytes.Equal(got, []byte("hello")) {
		t.Errorf("Head = %q, want %q", got, "hello")
	}
}

func TestHeadDoesNotRetainTheBigArray(t *testing.T) {
	big := make([]byte, 1<<20)
	copy(big, "header")
	got := Head(big, 6)
	if cap(got) != 6 {
		t.Errorf("cap(Head(big, 6)) = %d, want 6: the result still spans the whole allocation", cap(got))
	}
	if unsafe.SliceData(got) == unsafe.SliceData(big) {
		t.Error("Head shares big's backing array, so the 1 MiB allocation stays reachable")
	}
}

func TestHeadIsNotAliasedByLaterWrites(t *testing.T) {
	buf := []byte("abcdef")
	got := Head(buf, 3)
	buf[0] = 'Z'
	if !bytes.Equal(got, []byte("abc")) {
		t.Errorf("Head = %q after the caller wrote to buf, want %q", got, "abc")
	}
}

func TestHeadClampsToLength(t *testing.T) {
	got := Head([]byte("hi"), 10)
	if !bytes.Equal(got, []byte("hi")) {
		t.Errorf("Head = %q, want %q", got, "hi")
	}
	if cap(got) != 2 {
		t.Errorf("cap = %d, want 2", cap(got))
	}
}

func TestHeadEmptyAndNil(t *testing.T) {
	if got := Head(nil, 3); len(got) != 0 || cap(got) != 0 {
		t.Errorf("Head(nil, 3) = len %d cap %d, want 0 and 0", len(got), cap(got))
	}
	if got := Head([]byte("abc"), 0); len(got) != 0 || cap(got) != 0 {
		t.Errorf("Head(abc, 0) = len %d cap %d, want 0 and 0", len(got), cap(got))
	}
}

func TestHeadSingleByte(t *testing.T) {
	src := make([]byte, 4096)
	src[0] = 'q'
	got := Head(src, 1)
	if len(got) != 1 || got[0] != 'q' {
		t.Fatalf("Head = %q, want %q", got, "q")
	}
	if cap(got) != 1 {
		t.Errorf("cap = %d, want 1", cap(got))
	}
}
