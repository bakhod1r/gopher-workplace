package copybound

import (
	"bytes"
	"testing"
)

func TestFitTruncatesToN(t *testing.T) {
	got := Fit([]byte("hello"), 3)
	if !bytes.Equal(got, []byte("hel")) {
		t.Errorf("Fit = %q, want %q", got, "hel")
	}
}

func TestFitShorterSourceIsNotPadded(t *testing.T) {
	got := Fit([]byte("hi"), 8)
	if !bytes.Equal(got, []byte("hi")) {
		t.Errorf("Fit = %q, want %q — a short source must not be padded with zeros", got, "hi")
	}
	if len(got) != 2 {
		t.Errorf("len = %d, want 2", len(got))
	}
}

func TestFitExactSize(t *testing.T) {
	got := Fit([]byte("abcd"), 4)
	if !bytes.Equal(got, []byte("abcd")) {
		t.Errorf("Fit = %q, want %q", got, "abcd")
	}
}

func TestFitDoesNotAliasSource(t *testing.T) {
	src := []byte("payload")
	got := Fit(src, 7)
	copy(src, "ZZZZZZZ")
	if !bytes.Equal(got, []byte("payload")) {
		t.Errorf("Fit result changed with the source: %q", got)
	}
}

func TestFitEmptyCases(t *testing.T) {
	if got := Fit(nil, 4); got == nil || len(got) != 0 {
		t.Errorf("Fit(nil, 4) = %v, want an empty non-nil slice", got)
	}
	if got := Fit([]byte("abc"), 0); got == nil || len(got) != 0 {
		t.Errorf("Fit(abc, 0) = %v, want an empty non-nil slice", got)
	}
	if got := Fit([]byte("abc"), -1); got == nil || len(got) != 0 {
		t.Errorf("Fit(abc, -1) = %v, want an empty non-nil slice", got)
	}
}
