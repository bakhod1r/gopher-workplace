package decorateadaptermix

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestAsReaderReadsEverything(t *testing.T) {
	got, err := ReadString(AsReader(NewChunks("ab", "cd", "ef")))

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got != "abcdef" {
		t.Errorf("read %q, want %q", got, "abcdef")
	}
}

func TestAsReaderEmptySource(t *testing.T) {
	got, err := ReadString(AsReader(NewChunks()))

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got != "" {
		t.Errorf("read %q, want empty", got)
	}
}

func TestReadIntoASmallBuffer(t *testing.T) {
	r := AsReader(NewChunks("hello"))
	p := make([]byte, 2)

	var got []byte
	for {
		n, err := r.Read(p)
		got = append(got, p[:n]...)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if n == 0 {
			t.Fatal("Read returned (0, nil): the caller would loop forever")
		}
	}

	if string(got) != "hello" {
		t.Errorf("read %q, want %q", got, "hello")
	}
}

func TestReadReportsEOF(t *testing.T) {
	r := AsReader(NewChunks("ab"))
	p := make([]byte, 8)

	if n, err := r.Read(p); n != 2 || err != nil {
		t.Fatalf("first Read = (%d, %v), want (2, nil)", n, err)
	}

	n, err := r.Read(p)
	if n != 0 || !errors.Is(err, io.EOF) {
		t.Errorf("second Read = (%d, %v), want (0, io.EOF)", n, err)
	}
}

func TestEOFIsSticky(t *testing.T) {
	r := AsReader(NewChunks("ab"))
	io.ReadAll(r)

	for i := range 3 {
		if n, err := r.Read(make([]byte, 4)); n != 0 || !errors.Is(err, io.EOF) {
			t.Fatalf("Read #%d after EOF = (%d, %v), want (0, io.EOF)", i, n, err)
		}
	}
}

func TestPartsLongerThanTheBufferAreNotLost(t *testing.T) {
	got, err := io.ReadAll(AsReader(NewChunks(strings.Repeat("x", 100), "tail")))

	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if string(got) != strings.Repeat("x", 100)+"tail" {
		t.Errorf("read %d bytes, want %d", len(got), 104)
	}
}

func TestEmptyPartsAreSkipped(t *testing.T) {
	got, err := ReadString(AsReader(NewChunks("", "ab", "", "cd", "")))

	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got != "abcd" {
		t.Errorf("read %q, want %q", got, "abcd")
	}
}

func TestAdaptedReaderWorksWithTheStandardLibrary(t *testing.T) {
	var sb strings.Builder

	n, err := io.Copy(&sb, AsReader(NewChunks("ab", "cd")))
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if n != 4 || sb.String() != "abcd" {
		t.Errorf("copied %d bytes (%q), want 4 (abcd)", n, sb.String())
	}
}

func TestCountingReader(t *testing.T) {
	var n int

	got, err := ReadString(CountingReader(AsReader(NewChunks("ab", "cd")), &n))
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got != "abcd" {
		t.Errorf("read %q, want abcd: a counter must not change the bytes", got)
	}
	if n != 4 {
		t.Errorf("counted %d bytes, want 4", n)
	}
}

func TestCountingReaderCountsNothingForAnEmptySource(t *testing.T) {
	var n int
	ReadString(CountingReader(AsReader(NewChunks()), &n))

	if n != 0 {
		t.Errorf("counted %d bytes, want 0", n)
	}
}

func TestUpperReader(t *testing.T) {
	got, err := ReadString(UpperReader(AsReader(NewChunks("ab-cd"))))

	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got != "AB-CD" {
		t.Errorf("read %q, want %q", got, "AB-CD")
	}
}

func TestUpperReaderLeavesOtherBytesAlone(t *testing.T) {
	got, _ := ReadString(UpperReader(AsReader(NewChunks("a1B!", "\n"))))

	if got != "A1B!\n" {
		t.Errorf("read %q, want %q", got, "A1B!\n")
	}
}

func TestDecoratorsStack(t *testing.T) {
	var n int

	got, err := ReadString(CountingReader(UpperReader(AsReader(NewChunks("ab", "cd"))), &n))
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got != "ABCD" {
		t.Errorf("read %q, want ABCD", got)
	}
	if n != 4 {
		t.Errorf("counted %d bytes, want 4", n)
	}
}

func TestDecoratorsWorkOnAnyReader(t *testing.T) {
	got, err := ReadString(UpperReader(strings.NewReader("plain")))

	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got != "PLAIN" {
		t.Errorf("read %q, want PLAIN", got)
	}
}

func TestDecoratorPreservesEOF(t *testing.T) {
	r := CountingReader(AsReader(NewChunks("ab")), new(int))
	io.ReadAll(r)

	if n, err := r.Read(make([]byte, 4)); n != 0 || !errors.Is(err, io.EOF) {
		t.Errorf("Read after EOF = (%d, %v), want (0, io.EOF)", n, err)
	}
}
