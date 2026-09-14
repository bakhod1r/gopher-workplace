package stringdata

import (
	"testing"
	"unsafe"
)

func TestShareBytesSameString(t *testing.T) {
	s := "the quick brown fox jumps over the lazy dog"
	if !ShareBytes(s, s) {
		t.Error("ShareBytes(s, s) = false, want true")
	}
	alias := s
	if !ShareBytes(s, alias) {
		t.Error("assignment copied the header only, want ShareBytes = true")
	}
}

func TestShareBytesConversionCopies(t *testing.T) {
	b := []byte("the quick brown fox jumps over the lazy dog")
	first, second := string(b), string(b)
	if ShareBytes(first, second) {
		t.Error("two string(b) conversions shared bytes, want separate copies")
	}
	if unsafe.StringData(first) == unsafe.StringData(second) {
		t.Error("StringData matched for two conversions, test premise broken")
	}
}

func TestShareBytesUnsafeStringDoesNotCopy(t *testing.T) {
	b := []byte("the quick brown fox jumps over the lazy dog")
	view := unsafe.String(unsafe.SliceData(b), len(b))
	again := unsafe.String(unsafe.SliceData(b), len(b))
	if !ShareBytes(view, again) {
		t.Error("unsafe.String views of one []byte did not share bytes, want true")
	}
	if ShareBytes(view, string(b)) {
		t.Error("an unsafe.String view shared bytes with a string(b) copy, want false")
	}
}

func TestShareBytesLengthMatters(t *testing.T) {
	s := "the quick brown fox"
	if ShareBytes(s, s[:4]) {
		t.Error("ShareBytes(s, s[:4]) = true, want false because the lengths differ")
	}
	if unsafe.StringData(s) != unsafe.StringData(s[:4]) {
		t.Error("a prefix reslice moved the data pointer, test premise broken")
	}
}

func TestShareBytesEmpty(t *testing.T) {
	var s string
	if !ShareBytes(s, s) {
		t.Error("ShareBytes on one empty string with itself = false, want true")
	}
	if ShareBytes(s, "ab") {
		t.Error("an empty string shared bytes with a non-empty one, want false")
	}
}
