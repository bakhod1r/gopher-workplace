package spanendbeforestartbug

import "testing"

func TestSummarizeDropsInvertedSpan(t *testing.T) {
	got := Summarize([]Span{{"a", 0, 10}, {"b", 50, 40}})
	want := Stats{Total: 10, Dropped: 1}
	if got != want {
		t.Errorf("Summarize = %+v, want %+v — a negative duration must not shrink the total", got, want)
	}
}

func TestSummarizeKeepsZeroLengthSpan(t *testing.T) {
	got := Summarize([]Span{{"a", 5, 5}, {"b", 0, 10}})
	want := Stats{Total: 10, Dropped: 0}
	if got != want {
		t.Errorf("Summarize = %+v, want %+v — an instantaneous span is real data", got, want)
	}
}

func TestSummarizeAllValid(t *testing.T) {
	got := Summarize([]Span{{"a", 0, 3}, {"b", 10, 14}})
	want := Stats{Total: 7, Dropped: 0}
	if got != want {
		t.Errorf("Summarize = %+v, want %+v", got, want)
	}
}

func TestSummarizeAllInverted(t *testing.T) {
	got := Summarize([]Span{{"a", 9, 1}, {"b", 5, 4}})
	want := Stats{Total: 0, Dropped: 2}
	if got != want {
		t.Errorf("Summarize = %+v, want %+v", got, want)
	}
}

func TestSummarizeEmpty(t *testing.T) {
	if got := (Summarize(nil)); got != (Stats{}) {
		t.Errorf("Summarize = %+v, want zero Stats", got)
	}
}
