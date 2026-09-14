package iterstopbug

import (
	"slices"
	"testing"
)

func sample() *Log {
	l := &Log{}
	for _, e := range []string{"info: boot", "warn: slow disk", "err: disk lost", "err: retry", "info: done"} {
		l.Append(e)
	}
	return l
}

// noPanic runs f and turns a panic into a readable test failure.
func noPanic(t *testing.T, what string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s panicked: %v\nthe iterator kept calling yield after it reported false", what, r)
		}
	}()
	f()
}

func TestEntriesYieldsEverythingInOrder(t *testing.T) {
	l := sample()
	var got []string
	for e := range l.Entries() {
		got = append(got, e)
	}
	if want := l.entries; !slices.Equal(got, want) {
		t.Errorf("Entries yielded %v, want %v", got, want)
	}
}

func TestEmptyLog(t *testing.T) {
	var l Log
	n := 0
	for range l.Entries() {
		n++
	}
	if n != 0 {
		t.Errorf("an empty log yielded %d entries, want 0", n)
	}
}

// TestYieldFalseStopsTheIteration drives the sequence directly, so a yield
// called after it reported false is reported as a count, not a panic.
func TestYieldFalseStopsTheIteration(t *testing.T) {
	l := sample()

	calls := 0
	l.Entries()(func(string) bool {
		calls++
		return false
	})

	if calls != 1 {
		t.Errorf("yield was called %d times even though the first call reported false, want 1: the iterator must return as soon as the consumer stops",
			calls)
	}
}

func TestBreakStopsProduction(t *testing.T) {
	l := sample()
	l.ResetReads()

	noPanic(t, "breaking out of a range over Entries", func() {
		for range l.Entries() {
			break
		}
	})

	if got := l.Reads(); got != 1 {
		t.Errorf("the log produced %d entries after the consumer broke on the first, want 1", got)
	}
}

func TestFirstWithPrefixStopsAtTheMatch(t *testing.T) {
	l := sample()
	l.ResetReads()

	var got string
	var ok bool
	noPanic(t, "FirstWithPrefix", func() { got, ok = l.FirstWithPrefix("err:") })

	if got != "err: disk lost" || !ok {
		t.Fatalf("FirstWithPrefix = %q, %v, want \"err: disk lost\", true", got, ok)
	}
	if reads := l.Reads(); reads != 3 {
		t.Errorf("the log produced %d entries to find the third, want 3: the search must stop the iterator at the match",
			reads)
	}
}

func TestFirstWithPrefixNoMatchReadsEverything(t *testing.T) {
	l := sample()
	l.ResetReads()

	if got, ok := l.FirstWithPrefix("trace:"); ok {
		t.Fatalf("FirstWithPrefix = %q, %v, want \"\", false", got, ok)
	}
	if reads, want := l.Reads(), len(l.entries); reads != want {
		t.Errorf("the log produced %d entries with no match, want %d", reads, want)
	}
}

func TestEntriesIsRestartable(t *testing.T) {
	l := sample()

	first, second := 0, 0
	for range l.Entries() {
		first++
	}
	for range l.Entries() {
		second++
	}
	if want := len(l.entries); first != want || second != want {
		t.Errorf("ranged the same log twice: %d then %d entries, want %d both times", first, second, want)
	}
}
