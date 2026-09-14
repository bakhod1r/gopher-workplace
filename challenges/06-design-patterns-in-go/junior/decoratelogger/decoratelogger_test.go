package decoratelogger

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type shortWriter struct{ n int }

func (s shortWriter) Write(p []byte) (int, error) { return min(s.n, len(p)), io.ErrShortWrite }

type failWriter struct{ err error }

func (f failWriter) Write([]byte) (int, error) { return 0, f.err }

func TestCounterPassesDataThrough(t *testing.T) {
	var buf bytes.Buffer
	c := &Counter{W: &buf}

	n, err := c.Write([]byte("hello"))
	if n != 5 || err != nil {
		t.Fatalf("Write = %d, %v, want 5, nil", n, err)
	}
	if buf.String() != "hello" {
		t.Errorf("buffer = %q, want \"hello\"", buf.String())
	}
}

func TestCounterCounts(t *testing.T) {
	var buf bytes.Buffer
	c := &Counter{W: &buf}
	_, _ = c.Write([]byte("abc"))
	_, _ = c.Write([]byte("de"))

	if c.Bytes != 5 {
		t.Errorf("Bytes = %d, want 5", c.Bytes)
	}
	if c.Writes != 2 {
		t.Errorf("Writes = %d, want 2", c.Writes)
	}
}

func TestCounterForwardsErrors(t *testing.T) {
	want := errors.New("boom")
	c := &Counter{W: failWriter{err: want}}

	n, err := c.Write([]byte("abc"))
	if n != 0 || !errors.Is(err, want) {
		t.Errorf("Write = %d, %v, want 0, boom", n, err)
	}
	if c.Bytes != 0 {
		t.Errorf("Bytes = %d, want 0", c.Bytes)
	}
	if c.Writes != 1 {
		t.Errorf("Writes = %d, want 1: a failed write is still a write", c.Writes)
	}
}

func TestCounterCountsShortWrites(t *testing.T) {
	c := &Counter{W: shortWriter{n: 2}}
	n, err := c.Write([]byte("abcde"))
	if n != 2 || !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("Write = %d, %v, want 2, ErrShortWrite", n, err)
	}
	if c.Bytes != 2 {
		t.Errorf("Bytes = %d, want 2", c.Bytes)
	}
}

func TestPrefixer(t *testing.T) {
	var buf bytes.Buffer
	p := &Prefixer{W: &buf, Prefix: "> "}

	n, err := p.Write([]byte("hi"))
	if n != 2 || err != nil {
		t.Fatalf("Write = %d, %v, want 2, nil (the prefix is not the caller's bytes)", n, err)
	}
	if buf.String() != "> hi" {
		t.Errorf("buffer = %q, want \"> hi\"", buf.String())
	}
}

func TestPrefixerEveryWrite(t *testing.T) {
	var buf bytes.Buffer
	p := &Prefixer{W: &buf, Prefix: "# "}
	_, _ = p.Write([]byte("a"))
	_, _ = p.Write([]byte("b"))
	if buf.String() != "# a# b" {
		t.Errorf("buffer = %q, want \"# a# b\"", buf.String())
	}
}

func TestPrefixerEmptyPrefix(t *testing.T) {
	var buf bytes.Buffer
	p := &Prefixer{W: &buf}
	n, _ := p.Write([]byte("hi"))
	if n != 2 || buf.String() != "hi" {
		t.Errorf("Write = %d, buffer = %q, want 2, \"hi\"", n, buf.String())
	}
}

func TestDecoratorsCompose(t *testing.T) {
	var buf bytes.Buffer
	c := &Counter{W: &buf}
	p := &Prefixer{W: c, Prefix: "> "}

	_, _ = p.Write([]byte("hi"))

	if buf.String() != "> hi" {
		t.Errorf("buffer = %q, want \"> hi\"", buf.String())
	}
	if c.Bytes != 4 {
		t.Errorf("Bytes = %d, want 4: the counter sees the prefixed bytes", c.Bytes)
	}
}

func TestCounterUsableAsWriter(t *testing.T) {
	var buf bytes.Buffer
	c := &Counter{W: &buf}
	if _, err := io.WriteString(c, "via io.WriteString"); err != nil {
		t.Fatalf("WriteString error = %v", err)
	}
	if c.Bytes != int64(len("via io.WriteString")) {
		t.Errorf("Bytes = %d, want %d", c.Bytes, len("via io.WriteString"))
	}
}
