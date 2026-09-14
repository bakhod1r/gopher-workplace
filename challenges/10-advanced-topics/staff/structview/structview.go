// Package structview — Gopher Workplace challenge.
package structview

import "unsafe"

// Record is a fixed layout the decoder knows by offset.
type Record struct {
	Tag  byte
	N    uint64
	Name string
}

// Counter returns a pointer to the N field of the record, reached by
// pointer arithmetic rather than by field selection.
//
// The offset is a compile-time constant, so the result is the same address
// &p.N would give — this is the shape a generated decoder uses when the
// field is chosen at runtime.
//
// Examples:
//
//	*Counter(&r) = 5 sets r.N to 5
func Counter(p *Record) *uint64 {
	// CHANGE CODE BELOW THIS LINE
	return (*uint64)(unsafe.Add(unsafe.Pointer(p), unsafe.Sizeof(Record{}.Tag)))
	// CHANGE CODE ABOVE THIS LINE
}
