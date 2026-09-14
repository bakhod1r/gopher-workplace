package adapterfactorymix

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

var rows = [][]string{
	{"id", "name"},
	{"1", "ada"},
}

func TestFactoryCSV(t *testing.T) {
	enc, err := NewEncoder("csv")
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}

	if got := enc.Encode(rows); got != "id,name\n1,ada" {
		t.Errorf("Encode = %q, want %q", got, "id,name\n1,ada")
	}
}

func TestFactoryTSV(t *testing.T) {
	enc, _ := NewEncoder("tsv")

	if got := enc.Encode(rows); got != "id\tname\n1\tada" {
		t.Errorf("Encode = %q, want %q", got, "id\tname\n1\tada")
	}
}

func TestFactoryList(t *testing.T) {
	enc, _ := NewEncoder("list")

	want := "id\nname\n\n1\nada"
	if got := enc.Encode(rows); got != want {
		t.Errorf("Encode = %q, want %q", got, want)
	}
}

func TestFactoryUnknownFormat(t *testing.T) {
	enc, err := NewEncoder("yaml")

	if !errors.Is(err, ErrUnknownFormat) {
		t.Errorf("err = %v, want ErrUnknownFormat", err)
	}
	if enc != nil {
		t.Errorf("encoder = %v, want nil", enc)
	}
}

func TestFactoryEmptyRows(t *testing.T) {
	enc, _ := NewEncoder("csv")

	if got := enc.Encode(nil); got != "" {
		t.Errorf("Encode(nil) = %q, want empty", got)
	}
}

func TestEncodersAreInterchangeable(t *testing.T) {
	for _, format := range []string{"csv", "tsv", "list"} {
		enc, err := NewEncoder(format)
		if err != nil {
			t.Fatalf("%s: err = %v", format, err)
		}
		if enc.Encode(rows) == "" {
			t.Errorf("%s: encoded to an empty string", format)
		}
	}
}

func TestAdapterSplitsOnNewlines(t *testing.T) {
	sink := &Sink{}
	w := AsWriter(sink)

	n, err := io.WriteString(w, "a\nb\nc\n")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if n != 6 {
		t.Errorf("wrote %d bytes, want 6", n)
	}
	if !slices.Equal(sink.Lines, []string{"a", "b", "c"}) {
		t.Errorf("lines = %v, want [a b c]", sink.Lines)
	}
}

func TestAdapterBuffersAPartialLine(t *testing.T) {
	sink := &Sink{}
	w := AsWriter(sink)

	w.Write([]byte("ab"))
	if len(sink.Lines) != 0 {
		t.Fatalf("lines = %v, want none until a newline arrives", sink.Lines)
	}

	w.Write([]byte("cd\nef"))
	if !slices.Equal(sink.Lines, []string{"abcd"}) {
		t.Errorf("lines = %v, want [abcd]", sink.Lines)
	}
}

func TestCloseFlushesTheTail(t *testing.T) {
	sink := &Sink{}
	w := AsWriter(sink)

	io.WriteString(w, "a\nb")
	if err := w.Close(); err != nil {
		t.Fatalf("Close err = %v", err)
	}

	if !slices.Equal(sink.Lines, []string{"a", "b"}) {
		t.Errorf("lines = %v, want [a b]", sink.Lines)
	}
}

func TestCloseTwiceFlushesOnce(t *testing.T) {
	sink := &Sink{}
	w := AsWriter(sink)

	io.WriteString(w, "tail")
	w.Close()
	w.Close()

	if !slices.Equal(sink.Lines, []string{"tail"}) {
		t.Errorf("lines = %v, want [tail]", sink.Lines)
	}
}

func TestCloseWithNothingPending(t *testing.T) {
	sink := &Sink{}
	w := AsWriter(sink)

	io.WriteString(w, "a\n")
	w.Close()

	if !slices.Equal(sink.Lines, []string{"a"}) {
		t.Errorf("lines = %v, want [a]: an empty tail is not a line", sink.Lines)
	}
}

func TestBlankLinesSurvive(t *testing.T) {
	sink := &Sink{}
	w := AsWriter(sink)

	io.WriteString(w, "a\n\nb\n")
	w.Close()

	if !slices.Equal(sink.Lines, []string{"a", "", "b"}) {
		t.Errorf("lines = %v, want [a  b]", sink.Lines)
	}
}

func TestAdapterWorksWithTheStandardLibrary(t *testing.T) {
	sink := &Sink{}
	w := AsWriter(sink)

	if _, err := io.Copy(w, strings.NewReader("x\ny\n")); err != nil {
		t.Fatalf("err = %v", err)
	}
	w.Close()

	if !slices.Equal(sink.Lines, []string{"x", "y"}) {
		t.Errorf("lines = %v, want [x y]", sink.Lines)
	}
}

func TestWriteRows(t *testing.T) {
	sink := &Sink{}

	if err := WriteRows(sink, "csv", rows); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if !slices.Equal(sink.Lines, []string{"id,name", "1,ada"}) {
		t.Errorf("lines = %v, want [id,name 1,ada]", sink.Lines)
	}
}

func TestWriteRowsList(t *testing.T) {
	sink := &Sink{}

	if err := WriteRows(sink, "list", rows); err != nil {
		t.Fatalf("err = %v", err)
	}
	if !slices.Equal(sink.Lines, []string{"id", "name", "", "1", "ada"}) {
		t.Errorf("lines = %v, want [id name  1 ada]", sink.Lines)
	}
}

func TestWriteRowsUnknownFormatWritesNothing(t *testing.T) {
	sink := &Sink{}

	err := WriteRows(sink, "yaml", rows)

	if !errors.Is(err, ErrUnknownFormat) {
		t.Errorf("err = %v, want ErrUnknownFormat", err)
	}
	if len(sink.Lines) != 0 {
		t.Errorf("lines = %v, want none: the format is resolved before anything is written", sink.Lines)
	}
}
