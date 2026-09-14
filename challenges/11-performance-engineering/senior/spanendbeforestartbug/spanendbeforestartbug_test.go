package spanendbeforestartbug

import "testing"

func TestTotalOfWellFormedSpans(t *testing.T) {
	if got := TotalNS([]Span{{"a", 0, 10}, {"b", 10, 25}}); got != 25 {
		t.Errorf("TotalNS = %d, want 25", got)
	}
}

func TestMalformedSpanIsSkipped(t *testing.T) {
	if got := TotalNS([]Span{{"a", 0, 10}, {"b", 30, 20}}); got != 10 {
		t.Errorf("TotalNS = %d, want 10 — the malformed span was subtracted instead of skipped", got)
	}
}

func TestTotalIsNeverNegative(t *testing.T) {
	spans := []Span{{"a", 100, 0}, {"b", 200, 100}}
	if got := TotalNS(spans); got != 0 {
		t.Errorf("TotalNS = %d, want 0", got)
	}
}

func TestZeroLengthSpanCounts(t *testing.T) {
	if got := TotalNS([]Span{{"a", 5, 5}}); got != 0 {
		t.Errorf("TotalNS = %d, want 0", got)
	}
	if !Valid(Span{"a", 5, 5}) {
		t.Error("a zero-length span is well formed")
	}
}

func TestLongestAndDropped(t *testing.T) {
	spans := []Span{{"a", 0, 10}, {"b", 30, 20}, {"c", 0, 40}}
	if got := LongestName(spans); got != "c" {
		t.Errorf("LongestName = %q, want %q", got, "c")
	}
	if got := DroppedCount(spans); got != 1 {
		t.Errorf("DroppedCount = %d, want 1", got)
	}
}

func TestEmpty(t *testing.T) {
	if got := TotalNS(nil); got != 0 {
		t.Errorf("TotalNS(nil) = %d, want 0", got)
	}
	if got := LongestName(nil); got != "" {
		t.Errorf("LongestName(nil) = %q, want empty", got)
	}
}
