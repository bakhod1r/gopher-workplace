package zerocopyparse

import (
	"bytes"
	"testing"
)

func TestParseSplitsAtFirstEquals(t *testing.T) {
	f, ok := Parse([]byte("host=db1=primary"))
	if !ok || string(f.Key) != "host" || string(f.Value) != "db1=primary" {
		t.Errorf("Parse = %q, %t, want {host db1=primary}, true", f, ok)
	}
}

func TestParseFieldSurvivesBufferReuse(t *testing.T) {
	buf := []byte("host=db1")
	f, ok := Parse(buf)
	if !ok {
		t.Fatal("Parse reported false")
	}
	copy(buf, "port=543")
	if string(f.Key) != "host" || string(f.Value) != "db1" {
		t.Errorf("field became {%s %s} after the buffer was reused, want {host db1}", f.Key, f.Value)
	}
}

func TestParseCollectsRecordsFromOneBuffer(t *testing.T) {
	buf := make([]byte, 0, 32)
	var fields []Field
	for _, rec := range []string{"a=1", "b=2", "c=3"} {
		buf = append(buf[:0], rec...)
		f, _ := Parse(buf)
		fields = append(fields, f)
	}
	want := []string{"a=1", "b=2", "c=3"}
	for i, f := range fields {
		if got := string(f.Key) + "=" + string(f.Value); got != want[i] {
			t.Errorf("record %d = %q, want %q", i, got, want[i])
		}
	}
}

func TestParseKeyDoesNotOverrunIntoValue(t *testing.T) {
	f, _ := Parse([]byte("k=v"))
	f.Key = append(f.Key, 'X')
	if string(f.Value) != "v" {
		t.Errorf("appending to the key rewrote the value: %q", f.Value)
	}
}

func TestParseRejectsLineWithoutEquals(t *testing.T) {
	if _, ok := Parse([]byte("noequals")); ok {
		t.Error("Parse = true, want false")
	}
	if _, ok := Parse(nil); ok {
		t.Error("Parse(nil) = true, want false")
	}
}

// TestParseAllocatesOncePerRecord is the dial: owning the fields costs one
// copy of the line, not one per field and not a buffer-sized copy.
func TestParseAllocatesOncePerRecord(t *testing.T) {
	line := bytes.Repeat([]byte("x"), 64)
	line[10] = '='
	if got := testing.AllocsPerRun(100, func() { Parse(line) }); got > 1 {
		t.Errorf("AllocsPerRun = %v, want at most 1", got)
	}
}
