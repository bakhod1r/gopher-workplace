package bufaliasbug

import (
	"bytes"
	"testing"
)

func TestEncodeSingle(t *testing.T) {
	p := &BufferPool{}
	if got := Encode(p, 1, "a"); !bytes.Equal(got, []byte("1:a")) {
		t.Errorf("Encode = %q, want %q", got, "1:a")
	}
}

func TestEarlierResultSurvivesLaterEncode(t *testing.T) {
	p := &BufferPool{}
	first := Encode(p, 1, "a")
	Encode(p, 2, "b")
	if !bytes.Equal(first, []byte("1:a")) {
		t.Errorf("first result = %q, want %q — a later Encode reused its backing array", first, "1:a")
	}
}

func TestEncodeAllResultsAreDistinct(t *testing.T) {
	p := &BufferPool{}
	got := EncodeAll(p, []int{1, 2, 3}, []string{"a", "b", "c"})
	want := []string{"1:a", "2:b", "3:c"}
	for i := range want {
		if !bytes.Equal(got[i], []byte(want[i])) {
			t.Errorf("EncodeAll[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestMutatingTheResultDoesNotCorruptThePool(t *testing.T) {
	p := &BufferPool{}
	out := Encode(p, 9, "z")
	for i := range out {
		out[i] = 'X'
	}
	if got := Encode(p, 1, "a"); !bytes.Equal(got, []byte("1:a")) {
		t.Errorf("Encode = %q, want %q", got, "1:a")
	}
}

func TestPoolIsStillUsed(t *testing.T) {
	p := &BufferPool{}
	Encode(p, 1, "a")
	if len(p.free) != 1 {
		t.Errorf("pool holds %d buffers, want 1 — the buffer must still be returned", len(p.free))
	}
}
