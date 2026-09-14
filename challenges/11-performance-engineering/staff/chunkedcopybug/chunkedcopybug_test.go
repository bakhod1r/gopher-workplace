package chunkedcopybug

import (
	"bytes"
	"testing"
	"time"
)

func TestDrainExactMultipleOfTheChunk(t *testing.T) {
	got := Drain([]byte("abcdef"), 2)
	if string(got) != "abcdef" {
		t.Errorf("Drain = %q, want \"abcdef\"", got)
	}
}

func TestDrainPartialFinalChunk(t *testing.T) {
	got := Drain([]byte("abcde"), 2)
	if string(got) != "abcde" {
		t.Errorf("Drain = %q, want \"abcde\" — the last chunk is short, not absent", got)
	}
}

func TestDrainChunkLargerThanTheBuffer(t *testing.T) {
	got := Drain([]byte("abc"), 64)
	if string(got) != "abc" {
		t.Errorf("Drain = %q, want \"abc\"", got)
	}
}

func TestDrainSingleByte(t *testing.T) {
	got := Drain([]byte("a"), 4)
	if string(got) != "a" {
		t.Errorf("Drain = %q, want \"a\"", got)
	}
}

func TestDrainEmpty(t *testing.T) {
	if got := Drain(nil, 4); len(got) != 0 {
		t.Errorf("Drain = %q, want empty", got)
	}
}

func TestDrainScalesAndAllocatesOnce(t *testing.T) {
	src := make([]byte, 8<<20+7)
	for i := range src {
		src[i] = byte(i)
	}
	done := make(chan []byte, 1)
	go func() { done <- Drain(src, 64<<10) }()
	select {
	case got := <-done:
		if !bytes.Equal(got, src) {
			at := 0
			for at < len(src) && got[at] == src[at] {
				at++
			}
			t.Fatalf("Drain diverges from src at byte %d of %d — every byte must arrive, including the tail", at, len(src))
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Drain did not copy %d bytes in 3s — the copy must be linear in the buffer size", len(src))
	}
	small := make([]byte, 1<<20+3)
	if got := testing.AllocsPerRun(10, func() { _ = Drain(small, 4096) }); got != 1 {
		t.Errorf("AllocsPerRun = %v, want 1 — the destination is allocated once, not per chunk", got)
	}
}
