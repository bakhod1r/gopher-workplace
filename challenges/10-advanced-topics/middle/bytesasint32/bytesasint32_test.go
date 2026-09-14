package bytesasint32

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

func TestInt32s(t *testing.T) {
	src := make([]int32, 3)
	b := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(src))), 12)
	binary.NativeEndian.PutUint32(b[4:], 7)
	got, ok := Int32s(b)
	if !ok {
		t.Fatal("Int32s reported false on an aligned 12-byte slice")
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	if got[1] != 7 {
		t.Errorf("got[1] = %d, want 7", got[1])
	}
	got[2] = 9
	if src[2] != 9 {
		t.Error("the result is a copy; it must share b's storage")
	}
}

func TestInt32sBadLength(t *testing.T) {
	for _, n := range []int{1, 2, 3, 5, 7} {
		if _, ok := Int32s(make([]byte, n)); ok {
			t.Errorf("Int32s(len %d) reported ok, want false", n)
		}
	}
}

func TestInt32sEmpty(t *testing.T) {
	got, ok := Int32s(nil)
	if !ok {
		t.Error("Int32s(nil) reported false; zero elements is a valid result")
	}
	if len(got) != 0 {
		t.Errorf("len = %d, want 0", len(got))
	}
}

func TestInt32sMisaligned(t *testing.T) {
	backing := make([]int32, 4)
	b := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(backing))), 16)
	if _, ok := Int32s(b[1:5]); ok {
		t.Error("a misaligned slice reported ok, want false")
	}
}

func TestInt32sNoAlloc(t *testing.T) {
	src := make([]int32, 64)
	b := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(src))), 256)
	if n := testing.AllocsPerRun(200, func() { Int32s(b) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
