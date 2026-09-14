package structsizeorder

import (
	"testing"
	"unsafe"
)

func TestNewRecord(t *testing.T) {
	id, count, kind, enabled := NewRecord(1, 2, 3, true).Fields()
	if id != 1 || count != 2 || kind != 3 || !enabled {
		t.Errorf("Fields = %d, %d, %d, %v, want 1, 2, 3, true", id, count, kind, enabled)
	}
}

func TestZeroRecord(t *testing.T) {
	if z := NewRecord(0, 0, 0, false); z != (Record{}) {
		t.Errorf("NewRecord(zeros) = %+v, want the zero Record", z)
	}
	id, count, kind, enabled := Record{}.Fields()
	if id != 0 || count != 0 || kind != 0 || enabled {
		t.Errorf("zero Record Fields = %d, %d, %d, %v, want 0, 0, 0, false", id, count, kind, enabled)
	}
}

func TestFieldWidths(t *testing.T) {
	// The declared widths are what force the padding; narrower fields would
	// make the size test pass for the wrong reason.
	id, count, kind, _ := NewRecord(1<<40, 1<<20, 1<<12, true).Fields()
	if id != 1<<40 {
		t.Errorf("ID = %d, want %d — the field is not an int64", id, int64(1)<<40)
	}
	if count != 1<<20 {
		t.Errorf("Count = %d, want %d — the field is not an int32", count, int32(1)<<20)
	}
	if kind != 1<<12 {
		t.Errorf("Kind = %d, want %d — the field is not an int16", kind, int16(1)<<12)
	}
}

func TestRecordIsPacked(t *testing.T) {
	if got := unsafe.Sizeof(Record{}); got != 16 {
		t.Errorf("unsafe.Sizeof(Record{}) = %d, want 16 — declare the fields widest first", got)
	}
}

func TestRecordSliceIsPacked(t *testing.T) {
	rs := make([]Record, 1000)
	if got := unsafe.Sizeof(rs[0]) * 1000; got != 16000 {
		t.Errorf("1000 records occupy %d bytes, want 16000", got)
	}
}
