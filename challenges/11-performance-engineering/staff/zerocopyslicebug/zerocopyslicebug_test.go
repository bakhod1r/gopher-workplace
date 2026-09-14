package zerocopyslicebug

import (
	"bytes"
	"testing"
)

func TestChunkContents(t *testing.T) {
	got := Chunk([]byte("abcdef"), 2)
	want := []string{"ab", "cd", "ef"}
	if len(got) != len(want) {
		t.Fatalf("Chunk returned %d chunks, want %d", len(got), len(want))
	}
	for i := range want {
		if string(got[i]) != want[i] {
			t.Errorf("chunk %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestChunkRaggedTailAndEmpty(t *testing.T) {
	got := Chunk([]byte("abcde"), 2)
	if len(got) != 3 || string(got[2]) != "e" {
		t.Errorf("Chunk(abcde, 2) = %q, want the last chunk to be %q", got, "e")
	}
	if got := Chunk(nil, 4); got != nil {
		t.Errorf("Chunk(nil, 4) = %v, want nil", got)
	}
	if got := Chunk([]byte("ab"), 0); got != nil {
		t.Errorf("Chunk with size 0 = %v, want nil", got)
	}
}

func TestChunksAliasTheParent(t *testing.T) {
	buf := []byte("abcdef")
	chunks := Chunk(buf, 2)
	chunks[1][0] = 'X'
	if buf[2] != 'X' {
		t.Errorf("buf = %q, want the chunk to be a view into the parent, not a copy", buf)
	}
}

func TestAppendingToAChunkDoesNotTouchTheNext(t *testing.T) {
	buf := []byte("abcdef")
	chunks := Chunk(buf, 2)
	_ = append(chunks[0], 'Z')
	if string(chunks[1]) != "cd" {
		t.Errorf("chunk 1 = %q, want %q — appending to chunk 0 wrote over the next chunk", chunks[1], "cd")
	}
	if string(buf) != "abcdef" {
		t.Errorf("buf = %q, want %q — a caller's append reached into the parent buffer", buf, "abcdef")
	}
}

func TestChunkHasNoSpareCapacity(t *testing.T) {
	chunks := Chunk([]byte("abcdef"), 2)
	for i, c := range chunks {
		if got := Spare(c); got != 0 {
			t.Errorf("Spare(chunk %d) = %d, want 0 — the chunk carries the rest of the parent's capacity", i, got)
		}
	}
}

// TestAppendAtScaleKeepsChunksIntact is the staff dial: over a hundred
// thousand chunks, appending to each one in turn must leave every other chunk
// byte-identical.
func TestAppendAtScaleKeepsChunksIntact(t *testing.T) {
	const (
		chunks = 100000
		size   = 8
	)
	buf := make([]byte, chunks*size)
	for i := range buf {
		buf[i] = byte('a' + i%26)
	}
	want := append([]byte(nil), buf...)

	cs := Chunk(buf, size)
	if len(cs) != chunks {
		t.Fatalf("Chunk returned %d chunks, want %d", len(cs), chunks)
	}
	for i, c := range cs {
		_ = append(c, 0xFF)
		if i+1 < len(cs) && !bytes.Equal(cs[i+1], want[(i+1)*size:(i+2)*size]) {
			t.Fatalf("after appending to chunk %d, chunk %d = %q, want %q — the chunk was handed out with the parent's spare capacity", i, i+1, cs[i+1], want[(i+1)*size:(i+2)*size])
		}
	}
	if !bytes.Equal(buf, want) {
		t.Errorf("the parent buffer was modified by appends to the chunks handed out from it")
	}
}

func TestSplitPayloadSurvivesAHeaderAppend(t *testing.T) {
	buf := []byte("HDRbody")
	f := Split(buf, 3)
	if string(f.Header) != "HDR" {
		t.Fatalf("Header = %q, want %q", f.Header, "HDR")
	}
	if string(f.Payload) != "body" {
		t.Fatalf("Payload = %q, want %q", f.Payload, "body")
	}
	f.Header = append(f.Header, '!')
	if string(buf) != "HDRbody" {
		t.Errorf("buf = %q, want %q — appending to the header overwrote the payload in place", buf, "HDRbody")
	}
}
