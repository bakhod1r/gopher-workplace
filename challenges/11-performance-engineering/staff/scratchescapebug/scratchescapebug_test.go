package scratchescapebug

import "testing"

func TestAppendLabelRenders(t *testing.T) {
	if got := string(AppendLabel(nil, "req", 7)); got != "req-7" {
		t.Errorf("AppendLabel = %q, want \"req-7\"", got)
	}
}

func TestAppendLabelAppendsToExistingContent(t *testing.T) {
	dst := []byte("log: ")
	if got := string(AppendLabel(dst, "req", 1)); got != "log: req-1" {
		t.Errorf("AppendLabel = %q, want \"log: req-1\" — dst's contents must be kept", got)
	}
}

func TestAppendLabelUsesTheCallersBuffer(t *testing.T) {
	buf := make([]byte, 0, 64)
	out := AppendLabel(buf, "req", 3)
	if cap(out) != cap(buf) {
		t.Errorf("result capacity %d, caller buffer capacity %d — the caller's storage must be used", cap(out), cap(buf))
	}
}

func TestAppendLabelDoesNotAllocate(t *testing.T) {
	buf := make([]byte, 0, 64)
	if got := testing.AllocsPerRun(100, func() { AppendLabel(buf[:0], "req", 4242) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — a buffer was supplied, so nothing needs allocating", got)
	}
}

func TestAppendLabelNegativeId(t *testing.T) {
	if got := string(AppendLabel(nil, "x", -3)); got != "x--3" {
		t.Errorf("AppendLabel = %q, want \"x--3\"", got)
	}
}
