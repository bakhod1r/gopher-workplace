package headtail

import (
	"testing"
	"unsafe"
)

func TestHeadTail(t *testing.T) {
	a := []int{1, 2, 3}
	head, tail, ok := HeadTail(a)
	if !ok || head != 1 {
		t.Fatalf("head = %d, %v, want 1, true", head, ok)
	}
	if len(tail) != 2 || tail[0] != 2 || tail[1] != 3 {
		t.Errorf("tail = %v, want [2 3]", tail)
	}
}

func TestHeadTailSingle(t *testing.T) {
	head, tail, ok := HeadTail([]int{9})
	if !ok || head != 9 {
		t.Errorf("head = %d, %v, want 9, true", head, ok)
	}
	if len(tail) != 0 {
		t.Errorf("tail = %v, want empty", tail)
	}
}

func TestHeadTailEmpty(t *testing.T) {
	for _, a := range [][]int{nil, {}} {
		if head, tail, ok := HeadTail(a); ok || head != 0 || tail != nil {
			t.Errorf("HeadTail(%v) = %d, %v, %v, want 0, nil, false", a, head, tail, ok)
		}
	}
}

func TestHeadTailIsAView(t *testing.T) {
	a := []int{1, 2}
	_, tail, _ := HeadTail(a)
	if unsafe.SliceData(tail) != &a[1] {
		t.Fatal("tail is a copy; it must point into a")
	}
	tail[0] = 99
	if a[1] != 99 {
		t.Error("writes through tail must reach a")
	}
}
