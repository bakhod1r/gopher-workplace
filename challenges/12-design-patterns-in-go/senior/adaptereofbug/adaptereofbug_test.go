package adaptereofbug

import (
	"errors"
	"io"
	"testing"
)

// drain reads until io.EOF, giving up after a bounded number of calls so a reader
// that never signals the end fails the test instead of hanging it.
func drain(t *testing.T, r io.Reader, bufSize int) string {
	t.Helper()

	buf := make([]byte, bufSize)
	var out []byte
	for i := range 100 {
		n, err := r.Read(buf)
		out = append(out, buf[:n]...)
		if errors.Is(err, io.EOF) {
			return string(out)
		}
		if err != nil {
			t.Fatalf("Read error = %v", err)
		}
		if n == 0 && i > len(out)+8 {
			t.Fatalf("reader returned (0, nil) repeatedly after %q: the end of the stream must be io.EOF", out)
		}
	}
	t.Fatalf("reader never reported io.EOF after %q", out)
	return ""
}

func TestReadsEverything(t *testing.T) {
	r := NewAdapter(&SliceFrames{Data: []string{"ab", "cd"}})
	if got := drain(t, r, 8); got != "abcd" {
		t.Errorf("read %q, want \"abcd\"", got)
	}
}

func TestSmallBuffer(t *testing.T) {
	r := NewAdapter(&SliceFrames{Data: []string{"hello", "world"}})
	if got := drain(t, r, 3); got != "helloworld" {
		t.Errorf("read %q, want \"helloworld\"", got)
	}
}

func TestEndOfStreamIsEOF(t *testing.T) {
	r := NewAdapter(&SliceFrames{Data: []string{"a"}})

	n, err := r.Read(make([]byte, 8))
	if n != 1 || err != nil {
		t.Fatalf("first Read = %d, %v, want 1, nil", n, err)
	}

	n, err = r.Read(make([]byte, 8))
	if n != 0 || !errors.Is(err, io.EOF) {
		t.Errorf("Read at end = %d, %v, want 0, io.EOF", n, err)
	}
}

func TestEmptyTransport(t *testing.T) {
	r := NewAdapter(&SliceFrames{})
	n, err := r.Read(make([]byte, 8))
	if n != 0 || !errors.Is(err, io.EOF) {
		t.Errorf("Read = %d, %v, want 0, io.EOF", n, err)
	}
}

func TestEOFIsSticky(t *testing.T) {
	r := NewAdapter(&SliceFrames{})
	for range 3 {
		if n, err := r.Read(make([]byte, 8)); n != 0 || !errors.Is(err, io.EOF) {
			t.Fatalf("Read = %d, %v, want 0, io.EOF every time", n, err)
		}
	}
}

func TestZeroLengthBuffer(t *testing.T) {
	r := NewAdapter(&SliceFrames{Data: []string{"ab"}})
	if n, err := r.Read(nil); n != 0 || err != nil {
		t.Errorf("Read(nil) = %d, %v, want 0, nil", n, err)
	}
}
