package adapterwriterto

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type failWriter struct{ err error }

func (f failWriter) Write([]byte) (int, error) { return 0, f.err }

// shortWriter accepts limit bytes in total, then reports a short write.
type shortWriter struct {
	limit int
	buf   bytes.Buffer
}

func (s *shortWriter) Write(p []byte) (int, error) {
	room := s.limit - s.buf.Len()
	if room <= 0 {
		return 0, io.ErrShortWrite
	}
	if len(p) > room {
		n, _ := s.buf.Write(p[:room])
		return n, io.ErrShortWrite
	}
	return s.buf.Write(p)
}

func TestWriteTo(t *testing.T) {
	var buf bytes.Buffer
	n, err := Dump{R: &SliceRows{Data: []string{"a", "bb"}}}.WriteTo(&buf)
	if err != nil {
		t.Fatalf("WriteTo error = %v", err)
	}
	if buf.String() != "a\nbb\n" {
		t.Errorf("buffer = %q, want \"a\\nbb\\n\"", buf.String())
	}
	if n != 5 {
		t.Errorf("n = %d, want 5", n)
	}
}

func TestWriteToEmpty(t *testing.T) {
	var buf bytes.Buffer
	n, err := Dump{R: &SliceRows{}}.WriteTo(&buf)
	if n != 0 || err != nil {
		t.Errorf("WriteTo = %d, %v, want 0, nil", n, err)
	}
}

func TestWriteToNilRows(t *testing.T) {
	var buf bytes.Buffer
	n, err := Dump{}.WriteTo(&buf)
	if n != 0 || err != nil {
		t.Errorf("WriteTo = %d, %v, want 0, nil", n, err)
	}
}

func TestWriteToEmptyRowsStillGetNewlines(t *testing.T) {
	var buf bytes.Buffer
	n, err := Dump{R: &SliceRows{Data: []string{"", "x", ""}}}.WriteTo(&buf)
	if err != nil {
		t.Fatalf("WriteTo error = %v", err)
	}
	if buf.String() != "\nx\n\n" {
		t.Errorf("buffer = %q, want \"\\nx\\n\\n\"", buf.String())
	}
	if n != 4 {
		t.Errorf("n = %d, want 4", n)
	}
}

func TestWriteToForwardsErrors(t *testing.T) {
	want := errors.New("boom")
	n, err := Dump{R: &SliceRows{Data: []string{"a"}}}.WriteTo(failWriter{err: want})
	if !errors.Is(err, want) {
		t.Errorf("error = %v, want boom", err)
	}
	if n != 0 {
		t.Errorf("n = %d, want 0", n)
	}
}

func TestWriteToShortWrite(t *testing.T) {
	sw := &shortWriter{limit: 3}
	n, err := Dump{R: &SliceRows{Data: []string{"aa", "bb"}}}.WriteTo(sw)
	if !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("error = %v, want io.ErrShortWrite", err)
	}
	if n != int64(sw.buf.Len()) {
		t.Errorf("n = %d, want %d (what actually landed)", n, sw.buf.Len())
	}
}

func TestWriteToStopsAtFirstError(t *testing.T) {
	rows := &SliceRows{Data: []string{"a", "b", "c"}}
	_, _ = Dump{R: rows}.WriteTo(failWriter{err: errors.New("boom")})
	if rows.i > 1 {
		t.Errorf("consumed %d rows, want 1: WriteTo must stop at the first failure", rows.i)
	}
}

func TestSatisfiesWriterTo(t *testing.T) {
	var wt io.WriterTo = Dump{R: &SliceRows{Data: []string{"a"}}}
	var buf bytes.Buffer
	if _, err := wt.WriteTo(&buf); err != nil {
		t.Fatalf("WriteTo error = %v", err)
	}
	if buf.String() != "a\n" {
		t.Errorf("buffer = %q, want \"a\\n\"", buf.String())
	}
}

func TestReader(t *testing.T) {
	r := &Reader{D: Dump{R: &SliceRows{Data: []string{"a", "bb"}}}}
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll error = %v", err)
	}
	if string(got) != "a\nbb\n" {
		t.Errorf("read %q, want \"a\\nbb\\n\"", got)
	}
}

func TestReaderSmallBuffer(t *testing.T) {
	r := &Reader{D: Dump{R: &SliceRows{Data: []string{"hello"}}}}
	buf := make([]byte, 2)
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
	if string(out) != "hello\n" {
		t.Errorf("read %q, want \"hello\\n\"", out)
	}
}

func TestReaderEmpty(t *testing.T) {
	r := &Reader{D: Dump{R: &SliceRows{}}}
	n, err := r.Read(make([]byte, 4))
	if n != 0 || !errors.Is(err, io.EOF) {
		t.Errorf("Read = %d, %v, want 0, io.EOF", n, err)
	}
}

func TestReaderRendersOnce(t *testing.T) {
	rows := &SliceRows{Data: []string{"a", "b"}}
	r := &Reader{D: Dump{R: rows}}
	_, _ = io.ReadAll(r)
	if _, err := io.ReadAll(r); err != nil {
		t.Fatalf("second ReadAll error = %v", err)
	}
	if rows.i != 2 {
		t.Errorf("consumed %d rows, want 2: the result set must be pulled once", rows.i)
	}
}
