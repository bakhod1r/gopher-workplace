// Package structalign — Gopher Workplace challenge.
package structalign

// Record is the struct under measurement: a one-byte field followed by an
// eight-byte field.
type Record struct {
	Flag  byte
	Count int64
}

// Layout returns the size, the alignment and the offset of Count for Record.
//
// A struct's alignment is the alignment of its widest field, and its size is
// rounded up to a multiple of that alignment.
//
// Examples:
//
//	Layout() => 16, 8, 8 on a 64-bit build
func Layout() (size, align, countOffset uintptr) {
	panic("not implemented")
}
