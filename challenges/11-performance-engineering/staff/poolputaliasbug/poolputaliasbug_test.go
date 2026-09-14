package poolputaliasbug

import "testing"

func TestEncodeSingleRecord(t *testing.T) {
	e := NewEncoder()
	if got := string(e.Encode("a", "1")); got != "a:1" {
		t.Errorf("Encode = %q, want \"a:1\"", got)
	}
}

func TestEncodeEarlierResultSurvives(t *testing.T) {
	e := NewEncoder()
	first := e.Encode("a", "1")
	e.Encode("b", "2")
	if string(first) != "a:1" {
		t.Errorf("first result became %q, want \"a:1\" — a pooled buffer must not be handed to the caller", first)
	}
}

func TestEncodeCollectedResults(t *testing.T) {
	e := NewEncoder()
	var got [][]byte
	for _, kv := range [][2]string{{"a", "1"}, {"b", "2"}, {"c", "3"}} {
		got = append(got, e.Encode(kv[0], kv[1]))
	}
	for i, want := range []string{"a:1", "b:2", "c:3"} {
		if string(got[i]) != want {
			t.Errorf("record %d = %q, want %q", i, got[i], want)
		}
	}
}

func TestEncodeResultsDoNotShareMemory(t *testing.T) {
	e := NewEncoder()
	a := e.Encode("x", "1")
	b := e.Encode("y", "2")
	if &a[0] == &b[0] {
		t.Errorf("two results share a backing array")
	}
}

func TestEncodeAllocatesOncePerRecord(t *testing.T) {
	e := NewEncoder()
	if got := testing.AllocsPerRun(50, func() { e.Encode("key", "value") }); got > 1 {
		t.Errorf("AllocsPerRun = %v, want at most 1 — only the returned copy should allocate", got)
	}
}
