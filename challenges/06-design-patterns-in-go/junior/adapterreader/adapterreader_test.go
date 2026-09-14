package adapterreader

import (
	"errors"
	"io"
	"testing"
)

func TestReadAll(t *testing.T) {
	r := NewReader(&Chunks{Data: []string{"ab", "cd", "ef"}})
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll error = %v", err)
	}
	if string(got) != "abcdef" {
		t.Errorf("read %q, want \"abcdef\"", got)
	}
}

func TestSmallBufferSplitsChunks(t *testing.T) {
	r := NewReader(&Chunks{Data: []string{"hello", "world"}})
	buf := make([]byte, 3)
	var out []byte
	for {
		n, err := r.Read(buf)
		out = append(out, buf[:n]...)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("Read error = %v", err)
		}
	}
	if string(out) != "helloworld" {
		t.Errorf("read %q, want \"helloworld\"", out)
	}
}

func TestLargeBufferDoesNotOverreachOneChunk(t *testing.T) {
	r := NewReader(&Chunks{Data: []string{"ab", "cd"}})
	buf := make([]byte, 64)
	n, err := r.Read(buf)
	if err != nil {
		t.Fatalf("Read error = %v", err)
	}
	if n == 0 {
		t.Fatal("Read returned 0 bytes with data available")
	}
	if string(buf[:n]) != "ab" && string(buf[:n]) != "abcd" {
		t.Errorf("read %q, want \"ab\" or \"abcd\"", buf[:n])
	}
}

func TestEmptySource(t *testing.T) {
	r := NewReader(&Chunks{})
	n, err := r.Read(make([]byte, 4))
	if n != 0 || !errors.Is(err, io.EOF) {
		t.Errorf("Read = %d, %v, want 0, io.EOF", n, err)
	}
}

func TestEOFIsSticky(t *testing.T) {
	r := NewReader(&Chunks{Data: []string{"a"}})
	_, _ = io.ReadAll(r)
	for range 3 {
		if n, err := r.Read(make([]byte, 4)); n != 0 || !errors.Is(err, io.EOF) {
			t.Fatalf("Read after EOF = %d, %v, want 0, io.EOF", n, err)
		}
	}
}

func TestEmptyChunksAreSkipped(t *testing.T) {
	r := NewReader(&Chunks{Data: []string{"", "ab", "", "cd", ""}})
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll error = %v", err)
	}
	if string(got) != "abcd" {
		t.Errorf("read %q, want \"abcd\"", got)
	}
}

func TestZeroLengthBuffer(t *testing.T) {
	r := NewReader(&Chunks{Data: []string{"ab"}})
	n, err := r.Read(nil)
	if n != 0 || err != nil {
		t.Errorf("Read(nil) = %d, %v, want 0, nil", n, err)
	}
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "ab" {
		t.Errorf("ReadAll after zero-length read = %q, %v, want \"ab\", nil", got, err)
	}
}

func TestWorksWithCopy(t *testing.T) {
	r := NewReader(&Chunks{Data: []string{"one ", "two ", "three"}})
	var sb testWriter
	if _, err := io.Copy(&sb, r); err != nil {
		t.Fatalf("Copy error = %v", err)
	}
	if sb.s != "one two three" {
		t.Errorf("copied %q, want \"one two three\"", sb.s)
	}
}

type testWriter struct{ s string }

func (w *testWriter) Write(p []byte) (int, error) {
	w.s += string(p)
	return len(p), nil
}
