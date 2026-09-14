package trimbytes

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestTrimBothEnds(t *testing.T) {
	b := []byte("<<hi>>")
	got := Trim(b, []byte("<<"), []byte(">>"))
	if !bytes.Equal(got, []byte("hi")) {
		t.Errorf("Trim = %q, want %q", got, "hi")
	}
}

func TestTrimReturnsAView(t *testing.T) {
	b := []byte("<<hi>>")
	got := Trim(b, []byte("<<"), []byte(">>"))
	if unsafe.SliceData(got) != &b[2] {
		t.Error("the result must start inside b, not in a fresh array")
	}
	got[0] = 'H'
	if b[2] != 'H' {
		t.Errorf("b = %q, want the write through the result to be visible", b)
	}
}

func TestTrimOnlyWhenPresent(t *testing.T) {
	b := []byte("abc")
	got := Trim(b, []byte("x"), []byte("y"))
	if !bytes.Equal(got, []byte("abc")) {
		t.Errorf("Trim = %q, want %q when neither end matches", got, "abc")
	}
	got = Trim(b, []byte("a"), []byte("y"))
	if !bytes.Equal(got, []byte("bc")) {
		t.Errorf("Trim = %q, want %q", got, "bc")
	}
	got = Trim(b, []byte("x"), []byte("c"))
	if !bytes.Equal(got, []byte("ab")) {
		t.Errorf("Trim = %q, want %q", got, "ab")
	}
}

func TestTrimAtMostOnce(t *testing.T) {
	b := []byte("aaXaa")
	got := Trim(b, []byte("a"), []byte("a"))
	if !bytes.Equal(got, []byte("aXa")) {
		t.Errorf("Trim = %q, want %q: one prefix and one suffix only", got, "aXa")
	}
}

func TestTrimOverlappingEnds(t *testing.T) {
	b := []byte("ab")
	got := Trim(b, []byte("ab"), []byte("ab"))
	if len(got) != 0 {
		t.Errorf("Trim = %q, want empty: the suffix has nothing left to match", got)
	}
	single := []byte("a")
	if got := Trim(single, []byte("a"), []byte("a")); len(got) != 0 {
		t.Errorf("Trim = %q, want empty", got)
	}
}

func TestTrimEdgeInputs(t *testing.T) {
	if got := Trim(nil, []byte("a"), []byte("b")); got != nil {
		t.Errorf("Trim(nil) = %v, want nil", got)
	}
	b := []byte("abc")
	if got := Trim(b, nil, nil); !bytes.Equal(got, []byte("abc")) {
		t.Errorf("Trim(b, nil, nil) = %q, want %q", got, "abc")
	}
	empty := []byte{}
	if got := Trim(empty, []byte("a"), []byte("b")); len(got) != 0 {
		t.Errorf("Trim(empty) = %q, want empty", got)
	}
}
