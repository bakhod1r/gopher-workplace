package decoratecount

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type failReader struct{ err error }

func (f failReader) Read([]byte) (int, error) { return 0, f.err }

func TestCountingReaderPassesDataThrough(t *testing.T) {
	c := &CountingReader{R: strings.NewReader("hello")}
	got, err := io.ReadAll(c)
	if err != nil {
		t.Fatalf("ReadAll error = %v, want nil", err)
	}
	if string(got) != "hello" {
		t.Errorf("read %q, want \"hello\"", got)
	}
	if c.Bytes != 5 {
		t.Errorf("Bytes = %d, want 5", c.Bytes)
	}
}

func TestCountingReaderPreservesEOF(t *testing.T) {
	c := &CountingReader{R: strings.NewReader("")}
	n, err := c.Read(make([]byte, 4))
	if n != 0 || !errors.Is(err, io.EOF) {
		t.Errorf("Read = %d, %v, want 0, io.EOF", n, err)
	}
	if c.Reads != 1 {
		t.Errorf("Reads = %d, want 1", c.Reads)
	}
}

func TestCountingReaderForwardsErrors(t *testing.T) {
	want := errors.New("boom")
	c := &CountingReader{R: failReader{err: want}}
	n, err := c.Read(make([]byte, 4))
	if n != 0 || !errors.Is(err, want) {
		t.Errorf("Read = %d, %v, want 0, boom", n, err)
	}
	if c.Reads != 1 {
		t.Errorf("Reads = %d, want 1: a failed read is still a read", c.Reads)
	}
}

func TestCountingReaderCountsCalls(t *testing.T) {
	c := &CountingReader{R: strings.NewReader("abcdef")}
	buf := make([]byte, 2)
	for range 3 {
		if _, err := c.Read(buf); err != nil {
			t.Fatalf("Read error = %v", err)
		}
	}
	if c.Reads != 3 || c.Bytes != 6 {
		t.Errorf("Reads, Bytes = %d, %d, want 3, 6", c.Reads, c.Bytes)
	}
}

func TestLimitedReaderStopsAtBudget(t *testing.T) {
	l := &LimitedReader{R: strings.NewReader("hello"), N: 3}
	got, err := io.ReadAll(l)
	if err != nil {
		t.Fatalf("ReadAll error = %v, want nil", err)
	}
	if string(got) != "hel" {
		t.Errorf("read %q, want \"hel\"", got)
	}
}

func TestLimitedReaderZeroBudget(t *testing.T) {
	l := &LimitedReader{R: strings.NewReader("hello"), N: 0}
	n, err := l.Read(make([]byte, 4))
	if n != 0 || !errors.Is(err, io.EOF) {
		t.Errorf("Read = %d, %v, want 0, io.EOF", n, err)
	}
}

func TestLimitedReaderDoesNotTouchSourceWhenExhausted(t *testing.T) {
	src := &CountingReader{R: strings.NewReader("hello")}
	l := &LimitedReader{R: src, N: 0}
	_, _ = l.Read(make([]byte, 4))
	if src.Reads != 0 {
		t.Errorf("source Reads = %d, want 0: an exhausted limit must not read", src.Reads)
	}
}

func TestLimitedReaderBudgetLargerThanSource(t *testing.T) {
	l := &LimitedReader{R: strings.NewReader("hi"), N: 10}
	got, err := io.ReadAll(l)
	if err != nil || string(got) != "hi" {
		t.Errorf("ReadAll = %q, %v, want \"hi\", nil", got, err)
	}
}

func TestDecoratorsCompose(t *testing.T) {
	c := &CountingReader{R: strings.NewReader("hello world")}
	l := &LimitedReader{R: c, N: 5}

	got, err := io.ReadAll(l)
	if err != nil {
		t.Fatalf("ReadAll error = %v", err)
	}
	if string(got) != "hello" {
		t.Errorf("read %q, want \"hello\"", got)
	}
	if c.Bytes != 5 {
		t.Errorf("Bytes = %d, want 5: the limit must cap what the source is asked for", c.Bytes)
	}
}
