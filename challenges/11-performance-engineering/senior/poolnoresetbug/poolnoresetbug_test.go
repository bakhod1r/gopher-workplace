package poolnoresetbug

import (
	"strings"
	"testing"
)

func TestEncodeFirstRecord(t *testing.T) {
	e := NewEncoder()
	if got := e.Encode("a", "1"); got != "a=1;" {
		t.Errorf("Encode = %q, want \"a=1;\"", got)
	}
}

func TestEncodeSecondRecordIsClean(t *testing.T) {
	e := NewEncoder()
	e.Encode("a", "1")
	if got := e.Encode("b", "2"); got != "b=2;" {
		t.Errorf("Encode = %q, want \"b=2;\" — a recycled buffer must not carry the last record", got)
	}
}

func TestEncodeManyRecordsDoNotGrow(t *testing.T) {
	e := NewEncoder()
	var last string
	for i := 0; i < 50; i++ {
		last = e.Encode("k", "v")
	}
	if last != "k=v;" {
		t.Errorf("Encode = %q, want \"k=v;\"", last)
	}
	if strings.Count(last, ";") != 1 {
		t.Errorf("Encode = %q, want exactly one record", last)
	}
}

func TestEncodeEmptyValue(t *testing.T) {
	e := NewEncoder()
	e.Encode("a", "1")
	if got := e.Encode("b", ""); got != "b=;" {
		t.Errorf("Encode = %q, want \"b=;\"", got)
	}
}
