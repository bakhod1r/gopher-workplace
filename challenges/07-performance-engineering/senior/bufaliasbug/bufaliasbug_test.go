package bufaliasbug

import "testing"

func TestFormatSingleCall(t *testing.T) {
	var f Formatter
	if got := string(f.Format("a", "1")); got != "a=1" {
		t.Errorf("Format = %q, want \"a=1\"", got)
	}
}

func TestFormatEarlierResultSurvives(t *testing.T) {
	var f Formatter
	first := f.Format("a", "1")
	f.Format("b", "2")
	if string(first) != "a=1" {
		t.Errorf("first result became %q, want \"a=1\" — the caller's bytes must not be overwritten", first)
	}
}

func TestFormatCollectedResults(t *testing.T) {
	var f Formatter
	var got [][]byte
	for _, kv := range [][2]string{{"a", "1"}, {"b", "2"}, {"c", "3"}} {
		got = append(got, f.Format(kv[0], kv[1]))
	}
	want := []string{"a=1", "b=2", "c=3"}
	for i, w := range want {
		if string(got[i]) != w {
			t.Errorf("result %d = %q, want %q", i, got[i], w)
		}
	}
}

func TestFormatResultsDoNotShareMemory(t *testing.T) {
	var f Formatter
	a := f.Format("x", "1")
	b := f.Format("y", "2")
	if len(a) > 0 && len(b) > 0 && &a[0] == &b[0] {
		t.Errorf("two results share a backing array")
	}
}

func TestFormatEmptyValue(t *testing.T) {
	var f Formatter
	if got := string(f.Format("k", "")); got != "k=" {
		t.Errorf("Format = %q, want \"k=\"", got)
	}
}

func TestFormatReusesScratch(t *testing.T) {
	var f Formatter
	f.Format("aaaaaaaa", "bbbbbbbb")
	c := cap(f.scratch)
	f.Format("a", "1")
	if cap(f.scratch) != c {
		t.Errorf("scratch capacity changed from %d to %d; the buffer must be reused", c, cap(f.scratch))
	}
}
