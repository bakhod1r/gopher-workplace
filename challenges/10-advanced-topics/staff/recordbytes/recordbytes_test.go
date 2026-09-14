package recordbytes

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

func TestBytesLength(t *testing.T) {
	var h Header
	got := Bytes(&h)
	if uintptr(len(got)) != unsafe.Sizeof(Header{}) {
		t.Errorf("len = %d, want %d", len(got), unsafe.Sizeof(Header{}))
	}
	if uintptr(len(got)) != 16 {
		t.Errorf("len = %d, want 16: 4+2+2+8 with no padding", len(got))
	}
}

func TestBytesAliases(t *testing.T) {
	h := Header{Magic: 0x01020304, Version: 2, Flags: 3, Length: 9}
	b := Bytes(&h)
	if unsafe.Pointer(unsafe.SliceData(b)) != unsafe.Pointer(&h) {
		t.Fatal("the view does not start at the struct")
	}
	if got := binary.NativeEndian.Uint32(b[0:]); got != 0x01020304 {
		t.Errorf("first field = %#x, want %#x", got, uint32(0x01020304))
	}
	binary.NativeEndian.PutUint64(b[8:], 42)
	if h.Length != 42 {
		t.Errorf("h.Length = %d, want 42: writes must reach the struct", h.Length)
	}
}

func TestBytesNil(t *testing.T) {
	if got := Bytes(nil); got != nil {
		t.Errorf("Bytes(nil) = %v, want nil", got)
	}
}

func TestBytesNoAlloc(t *testing.T) {
	var h Header
	if n := testing.AllocsPerRun(200, func() { _ = Bytes(&h) }); n != 0 {
		t.Errorf("allocs = %v, want 0: this is a header, not a copy", n)
	}
}
