package decoratecopybug

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

type failWriter struct{ err error }

func (f failWriter) Write([]byte) (int, error) { return 0, f.err }

var (
	sinkN   int
	sinkErr error
)

func TestPassesCleanDataThrough(t *testing.T) {
	var buf bytes.Buffer
	r := &Redactor{W: &buf, Secret: "hunter2"}

	n, err := r.Write([]byte("all clear"))
	if n != 9 || err != nil {
		t.Fatalf("Write = %d, %v, want 9, nil", n, err)
	}
	if buf.String() != "all clear" {
		t.Errorf("buffer = %q, want \"all clear\"", buf.String())
	}
	if r.Hits != 0 {
		t.Errorf("Hits = %d, want 0", r.Hits)
	}
}

func TestRedacts(t *testing.T) {
	var buf bytes.Buffer
	r := &Redactor{W: &buf, Secret: "hunter2"}

	n, err := r.Write([]byte("pw=hunter2 ok"))
	if err != nil {
		t.Fatalf("Write error = %v", err)
	}
	if n != len("pw=hunter2 ok") {
		t.Errorf("Write = %d, want %d (the caller's byte count)", n, len("pw=hunter2 ok"))
	}
	if buf.String() != "pw=*** ok" {
		t.Errorf("buffer = %q, want \"pw=*** ok\"", buf.String())
	}
	if r.Hits != 1 {
		t.Errorf("Hits = %d, want 1", r.Hits)
	}
}

func TestRedactsEveryOccurrence(t *testing.T) {
	var buf bytes.Buffer
	r := &Redactor{W: &buf, Secret: "s3cr3t"}
	_, _ = r.Write([]byte("a s3cr3t b s3cr3t c"))
	if buf.String() != "a *** b *** c" {
		t.Errorf("buffer = %q, want \"a *** b *** c\"", buf.String())
	}
	if r.Hits != 1 {
		t.Errorf("Hits = %d, want 1 (one Write, however many matches)", r.Hits)
	}
}

func TestEmptySecretRedactsNothing(t *testing.T) {
	var buf bytes.Buffer
	r := &Redactor{W: &buf}
	if _, err := r.Write([]byte("abc")); err != nil {
		t.Fatalf("Write error = %v", err)
	}
	if buf.String() != "abc" {
		t.Errorf("buffer = %q, want \"abc\"", buf.String())
	}
	if r.Hits != 0 {
		t.Errorf("Hits = %d, want 0", r.Hits)
	}
}

func TestForwardsErrors(t *testing.T) {
	want := errors.New("boom")
	r := &Redactor{W: failWriter{err: want}, Secret: "x"}
	if _, err := r.Write([]byte("abc")); !errors.Is(err, want) {
		t.Errorf("error = %v, want boom", err)
	}
}

func TestDoesNotRetainTheCallersBuffer(t *testing.T) {
	var buf bytes.Buffer
	r := &Redactor{W: &buf, Secret: "zz"}

	p := []byte("payload")
	_, _ = r.Write(p)
	copy(p, "XXXXXXX")

	if buf.String() != "payload" {
		t.Errorf("buffer = %q, want \"payload\": the write must complete before Write returns", buf.String())
	}
}

func TestUsableAsWriter(t *testing.T) {
	var buf bytes.Buffer
	r := &Redactor{W: &buf, Secret: "k"}
	if _, err := io.Copy(r, strings.NewReader("no secrets here")); err != nil {
		t.Fatalf("Copy error = %v", err)
	}
	if buf.String() != "no secrets here" {
		t.Errorf("buffer = %q", buf.String())
	}
}

// TestAllocationsAreFlat is the graded test: the common path carries no secret and
// must not allocate, and no path may allocate in proportion to the payload size.
func TestAllocationsAreFlat(t *testing.T) {
	var buf bytes.Buffer
	r := &Redactor{W: &buf, Secret: "hunter2"}

	for _, size := range []int{4 << 10, 64 << 10} {
		clean := bytes.Repeat([]byte("a"), size)
		buf.Reset()
		got := testing.AllocsPerRun(20, func() {
			buf.Reset()
			sinkN, sinkErr = r.Write(clean)
		})
		if got > 0 {
			t.Errorf("clean payload of %d bytes: allocs = %.0f, want 0", size, got)
		}

		dirty := append(bytes.Repeat([]byte("a"), size), "hunter2"...)
		got = testing.AllocsPerRun(20, func() {
			buf.Reset()
			sinkN, sinkErr = r.Write(dirty)
		})
		if got > 2 {
			t.Errorf("secret-bearing payload of %d bytes: allocs = %.0f, want at most 2", size, got)
		}
	}
}

func BenchmarkWriteClean(b *testing.B) {
	var buf bytes.Buffer
	r := &Redactor{W: &buf, Secret: "hunter2"}
	payload := bytes.Repeat([]byte("a"), 64<<10)
	b.ReportAllocs()
	for b.Loop() {
		buf.Reset()
		sinkN, sinkErr = r.Write(payload)
	}
}
