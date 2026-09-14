package byteslicereusebug

import (
	"strconv"
	"testing"
)

func TestEncodeRecordsAreIndependent(t *testing.T) {
	got := Encode([]int{1, 2, 3})
	want := []string{"id-1", "id-2", "id-3"}
	for i, w := range want {
		if string(got[i]) != w {
			t.Errorf("record %d = %q, want %q — each record must survive the next one", got[i], w, w)
		}
	}
}

func TestEncodeSingleId(t *testing.T) {
	got := Encode([]int{7})
	if len(got) != 1 || string(got[0]) != "id-7" {
		t.Errorf("Encode = %q, want [id-7]", got)
	}
}

func TestEncodeEmpty(t *testing.T) {
	got := Encode(nil)
	if got == nil || len(got) != 0 {
		t.Errorf("Encode = %v, want empty non-nil slice", got)
	}
}

func TestEncodeRecordsDoNotShareMemory(t *testing.T) {
	got := Encode([]int{1, 2})
	if &got[0][0] == &got[1][0] {
		t.Errorf("two records share a backing array")
	}
}

func TestEncodeAllocatesPerRecordOnly(t *testing.T) {
	ids := make([]int, 100)
	for i := range ids {
		ids[i] = i
	}
	if got := testing.AllocsPerRun(20, func() { Encode(ids) }); got > 102 {
		t.Errorf("AllocsPerRun = %v, want at most 102 — one per record plus the two slices", got)
	}
}

func TestEncodeLongIds(t *testing.T) {
	got := Encode([]int{1, 1234567890})
	if string(got[0]) != "id-1" || string(got[1]) != "id-"+strconv.Itoa(1234567890) {
		t.Errorf("Encode = %q", got)
	}
}
