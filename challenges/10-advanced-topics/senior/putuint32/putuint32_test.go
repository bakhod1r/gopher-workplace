package putuint32

import (
	"encoding/binary"
	"testing"
)

func TestPutUint32(t *testing.T) {
	b := make([]byte, 12)
	if !PutUint32(b, 4, 0x01020304) {
		t.Fatal("PutUint32 = false, want true")
	}
	if got := binary.LittleEndian.Uint32(b[4:]); got != 0x01020304 {
		t.Errorf("stored %#x, want %#x", got, uint32(0x01020304))
	}
}

func TestPutUint32Bounds(t *testing.T) {
	b := make([]byte, 8)
	for _, off := range []int{-1, -100, 5, 8, 99} {
		if PutUint32(b, off, 1) {
			t.Errorf("PutUint32(len 8, off %d) = true, want false", off)
		}
	}
	if !PutUint32(b, 4, 1) {
		t.Error("off 4 with len 8 fits and must report true")
	}
	if PutUint32(nil, 0, 1) {
		t.Error("PutUint32(nil) = true, want false")
	}
}

func TestPutUint32WritesNothingOnFailure(t *testing.T) {
	b := make([]byte, 8)
	for i := range b {
		b[i] = 0xAA
	}
	PutUint32(b, 6, 0)
	for i, v := range b {
		if v != 0xAA {
			t.Fatalf("b[%d] = %#x, want 0xAA: a rejected write must not touch the buffer", i, v)
		}
	}
}

func TestPutUint32NoAlloc(t *testing.T) {
	b := make([]byte, 64)
	if n := testing.AllocsPerRun(200, func() { PutUint32(b, 16, 1) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
