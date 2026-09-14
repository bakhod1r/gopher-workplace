package zerocopyslicebug

import (
	"bytes"
	"testing"
)

func TestHeadContent(t *testing.T) {
	if got := string(Head([]byte("abcdef"), 3)); got != "abc" {
		t.Errorf("Head = %q, want \"abc\"", got)
	}
}

func TestHeadSurvivesBufferReuse(t *testing.T) {
	buf := []byte("abcdef")
	got := Head(buf, 3)
	copy(buf, "ZZZZZZ")
	if string(got) != "abc" {
		t.Errorf("Head became %q after the buffer was reused, want \"abc\"", got)
	}
}

func TestHeadDoesNotShareMemory(t *testing.T) {
	buf := []byte("abcdef")
	got := Head(buf, 3)
	if len(got) > 0 && &got[0] == &buf[0] {
		t.Errorf("the result aliases the decode buffer")
	}
}

func TestHeadClampsN(t *testing.T) {
	if got := string(Head([]byte("ab"), 10)); got != "ab" {
		t.Errorf("Head = %q, want \"ab\"", got)
	}
	if got := Head([]byte("ab"), 0); len(got) != 0 {
		t.Errorf("Head = %v, want no bytes", got)
	}
}

func TestHeadAllocatesOnce(t *testing.T) {
	buf := bytes.Repeat([]byte("x"), 4096)
	if got := testing.AllocsPerRun(50, func() { Head(buf, 1024) }); got > 1 {
		t.Errorf("AllocsPerRun = %v, want at most 1 — copy the prefix, not the whole buffer twice", got)
	}
}
