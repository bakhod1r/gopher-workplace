package byteslicereusebug

import (
	"strconv"
	"testing"
)

func TestNextReadsOneRecord(t *testing.T) {
	r := NewReader([]byte("ab\ncd"))
	got, ok := r.Next()
	if !ok || string(got) != "ab" {
		t.Errorf("Next = %q, %v, want %q, true", got, ok, "ab")
	}
	if r.Records() != 1 {
		t.Errorf("Records = %d, want 1", r.Records())
	}
}

func TestNextTrimsAndTerminates(t *testing.T) {
	r := NewReader([]byte("   ab"))
	got, ok := r.Next()
	if !ok || string(got) != "ab" {
		t.Errorf("Next = %q, %v, want %q, true", got, ok, "ab")
	}
	if _, ok := r.Next(); ok {
		t.Errorf("Next after the last record returned ok=true")
	}
	if _, ok := NewReader(nil).Next(); ok {
		t.Errorf("Next on an empty payload returned ok=true")
	}
}

func TestReadAllKeepsEveryRecord(t *testing.T) {
	got := ReadAll([]byte("alpha\nbeta\ngamma"))
	want := []string{"alpha", "beta", "gamma"}
	if len(got) != len(want) {
		t.Fatalf("ReadAll returned %d records, want %d", len(got), len(want))
	}
	for i := range want {
		if string(got[i]) != want[i] {
			t.Errorf("record %d = %q, want %q — an earlier record was overwritten by a later read", i, got[i], want[i])
		}
	}
}

func TestHeldRecordSurvivesTheNextRead(t *testing.T) {
	r := NewReader([]byte("first\nsecond"))
	first, _ := r.Next()
	r.Next()
	if string(first) != "first" {
		t.Errorf("held record = %q, want %q — the second read wrote through the first result", first, "first")
	}
}

func TestDistinctAtScale(t *testing.T) {
	const n = 100_000
	var payload []byte
	for i := 0; i < n; i++ {
		payload = strconv.AppendInt(payload, int64(i), 10)
		payload = append(payload, '\n')
	}
	if got := Distinct(payload); got != n {
		t.Errorf("Distinct over %d unique records = %d, want %d — every record aliases the same buffer", n, got, n)
	}
}

func TestReadAllAtScaleIsOrdered(t *testing.T) {
	const n = 100_000
	var payload []byte
	for i := 0; i < n; i++ {
		payload = strconv.AppendInt(payload, int64(i), 10)
		payload = append(payload, '\n')
	}
	recs := ReadAll(payload)
	if len(recs) != n {
		t.Fatalf("ReadAll returned %d records, want %d", len(recs), n)
	}
	for i, rec := range recs {
		if string(rec) != strconv.Itoa(i) {
			t.Fatalf("record %d = %q, want %q", i, rec, strconv.Itoa(i))
		}
	}
}
