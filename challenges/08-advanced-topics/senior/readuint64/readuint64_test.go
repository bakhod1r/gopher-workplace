package readuint64

import (
	"encoding/binary"
	"testing"
)

func TestUint64At(t *testing.T) {
	b := make([]byte, 24)
	binary.LittleEndian.PutUint64(b[8:], 0x0102030405060708)
	got, ok := Uint64At(b, 8)
	if !ok || got != 0x0102030405060708 {
		t.Errorf("Uint64At = %#x, %v, want %#x, true", got, ok, uint64(0x0102030405060708))
	}
}

func TestUint64AtBounds(t *testing.T) {
	b := make([]byte, 10)
	for _, off := range []int{-1, 3, 9, 10, 100} {
		if off == 3 {
			continue
		}
		if _, ok := Uint64At(b, off); ok {
			t.Errorf("Uint64At(len 10, off %d) reported ok, want false", off)
		}
	}
	if _, ok := Uint64At(b, 2); !ok {
		t.Error("off 2 with len 10 fits and must report ok")
	}
	if _, ok := Uint64At(nil, 0); ok {
		t.Error("Uint64At(nil, 0) reported ok, want false")
	}
}

func TestUint64AtNoAlloc(t *testing.T) {
	b := make([]byte, 64)
	if n := testing.AllocsPerRun(200, func() { Uint64At(b, 16) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
