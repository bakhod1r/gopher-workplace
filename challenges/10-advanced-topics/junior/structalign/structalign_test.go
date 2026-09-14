package structalign

import (
	"testing"
	"unsafe"
)

func TestLayoutMatchesUnsafe(t *testing.T) {
	var r Record
	size, align, off := Layout()
	if size != unsafe.Sizeof(r) {
		t.Errorf("size = %d, want %d", size, unsafe.Sizeof(r))
	}
	if align != unsafe.Alignof(r) {
		t.Errorf("align = %d, want %d", align, unsafe.Alignof(r))
	}
	if off != unsafe.Offsetof(r.Count) {
		t.Errorf("Count offset = %d, want %d", off, unsafe.Offsetof(r.Count))
	}
}

func TestLayoutAlignIsWidestField(t *testing.T) {
	var c int64
	_, align, _ := Layout()
	if align != unsafe.Alignof(c) {
		t.Errorf("align = %d, want the int64 alignment %d", align, unsafe.Alignof(c))
	}
}

func TestLayoutSizeIsMultipleOfAlign(t *testing.T) {
	size, align, _ := Layout()
	if align == 0 {
		t.Fatal("align = 0")
	}
	if size%align != 0 {
		t.Errorf("size %d is not a multiple of align %d", size, align)
	}
}

func TestLayoutSizeExceedsFieldWidths(t *testing.T) {
	var (
		f byte
		c int64
	)
	size, _, off := Layout()
	if want := unsafe.Sizeof(f) + unsafe.Sizeof(c); size < want {
		t.Errorf("size = %d, want at least %d", size, want)
	}
	if off < unsafe.Sizeof(f) {
		t.Errorf("Count offset = %d, want at least %d because Flag comes first", off, unsafe.Sizeof(f))
	}
}
