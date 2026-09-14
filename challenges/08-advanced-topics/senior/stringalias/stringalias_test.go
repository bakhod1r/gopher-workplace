package stringalias

import (
	"testing"
	"unsafe"
)

func TestSnapshotReturnsTheContents(t *testing.T) {
	if got := Snapshot([]byte("alpha")); got != "alpha" {
		t.Errorf("Snapshot = %q, want %q", got, "alpha")
	}
}

func TestSnapshotSurvivesBufferReuse(t *testing.T) {
	buf := []byte("alpha")
	got := Snapshot(buf)
	copy(buf, "OMEGA")
	if got != "alpha" {
		t.Errorf("Snapshot = %q after the buffer was overwritten, want %q", got, "alpha")
	}
}

func TestSnapshotDoesNotAliasTheBuffer(t *testing.T) {
	buf := []byte("payload")
	got := Snapshot(buf)
	if unsafe.StringData(got) == unsafe.SliceData(buf) || Aliases(got, buf) {
		t.Error("the returned string points into the caller's buffer")
	}
}

func TestSnapshotSingleByteMutation(t *testing.T) {
	buf := []byte{'x'}
	got := Snapshot(buf)
	buf[0] = 'y'
	if got != "x" {
		t.Errorf("Snapshot = %q, want %q", got, "x")
	}
}

func TestSnapshotEmptyAndNil(t *testing.T) {
	if got := Snapshot([]byte{}); got != "" {
		t.Errorf("Snapshot(empty) = %q, want %q", got, "")
	}
	if got := Snapshot(nil); got != "" {
		t.Errorf("Snapshot(nil) = %q, want %q", got, "")
	}
}

func TestSnapshotIndependentPerCall(t *testing.T) {
	buf := []byte("one")
	first := Snapshot(buf)
	copy(buf, "two")
	second := Snapshot(buf)
	if first != "one" || second != "two" {
		t.Errorf("got %q and %q, want %q and %q", first, second, "one", "two")
	}
}
