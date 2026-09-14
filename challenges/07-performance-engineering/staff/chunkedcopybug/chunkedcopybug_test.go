package chunkedcopybug

import (
	"bytes"
	"testing"
)

func TestCopyInOneChunk(t *testing.T) {
	dst := make([]byte, 4)
	c := NewCopier()
	if got := c.Copy(dst, []byte("abcd"), 9); got != 4 {
		t.Errorf("Copy = %d, want 4", got)
	}
	if string(dst) != "abcd" {
		t.Errorf("dst = %q, want %q", dst, "abcd")
	}
	if c.Chunks() != 1 {
		t.Errorf("Chunks = %d, want 1", c.Chunks())
	}
}

func TestCopyEmpty(t *testing.T) {
	c := NewCopier()
	if got := c.Copy(nil, nil, 8); got != 0 {
		t.Errorf("Copy = %d, want 0", got)
	}
	if c.Copied() != 0 {
		t.Errorf("Copied = %d, want 0", c.Copied())
	}
}

func TestCopyAcrossChunks(t *testing.T) {
	src := []byte("abcdefgh")
	dst := make([]byte, len(src))
	c := NewCopier()
	c.Copy(dst, src, 2)
	if !bytes.Equal(dst, src) {
		t.Errorf("dst = %q, want %q — later chunks are reading from the start of the source", dst, src)
	}
}

func TestCopyAllRoundTrips(t *testing.T) {
	src := make([]byte, 5_000)
	for i := range src {
		src[i] = byte(i)
	}
	dst, _ := CopyAll(src)
	if !bytes.Equal(dst, src) {
		t.Errorf("CopyAll did not reproduce the source — the chunk loop copies the wrong window")
	}
}

func TestCopiedBytesAreLinearInTheInput(t *testing.T) {
	const n = 100_000
	src := make([]byte, n)
	for i := range src {
		src[i] = byte(i)
	}
	dst := make([]byte, n)
	c := NewCopier()
	c.Copy(dst, src, DefaultChunk)
	if c.Copied() > 4*n {
		t.Errorf("Copied = %d bytes for a %d byte payload, want at most %d — the transfer is quadratic in the payload size", c.Copied(), n, 4*n)
	}
	if c.Copied() != n {
		t.Errorf("Copied = %d, want exactly %d", c.Copied(), n)
	}
}

func TestChunkCountMatchesThePayload(t *testing.T) {
	const n = 100_000
	src := make([]byte, n)
	dst := make([]byte, n)
	c := NewCopier()
	c.Copy(dst, src, DefaultChunk)
	want := (n + DefaultChunk - 1) / DefaultChunk
	if c.Chunks() != want {
		t.Errorf("Chunks = %d, want %d", c.Chunks(), want)
	}
}
