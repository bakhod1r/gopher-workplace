package appendcopy

import (
	"testing"
	"unsafe"
)

func TestAppendCopy(t *testing.T) {
	got := AppendCopy([]int{1, 2}, 3)
	want := []int{1, 2, 3}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestAppendCopyLeavesSpareCapacityAlone(t *testing.T) {
	backing := make([]int, 4)
	for i := range backing {
		backing[i] = 9
	}
	head := backing[:1]
	AppendCopy(head, 5)
	if backing[1] != 9 {
		t.Errorf("backing[1] = %d, want 9: the append wrote into shared capacity", backing[1])
	}
}

func TestAppendCopyNewArray(t *testing.T) {
	dst := make([]int, 2, 16)
	got := AppendCopy(dst, 3)
	if unsafe.SliceData(got) == unsafe.SliceData(dst) {
		t.Error("result shares dst's array; it must be fresh")
	}
}

func TestAppendCopyNil(t *testing.T) {
	got := AppendCopy(nil, 7)
	if len(got) != 1 || got[0] != 7 {
		t.Errorf("AppendCopy(nil, 7) = %v, want [7]", got)
	}
}
