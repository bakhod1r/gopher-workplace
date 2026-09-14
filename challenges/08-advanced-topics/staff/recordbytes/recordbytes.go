// Package recordbytes — Gopher Workplace challenge.
package recordbytes

import "unsafe"

// Header is a fixed-layout record with no pointer fields, so viewing it
// as bytes does not hide anything from the garbage collector.
type Header struct {
	Magic   uint32
	Version uint16
	Flags   uint16
	Length  uint64
}

// Bytes returns a view of the header's memory as bytes.
//
// The result aliases the struct — writes through it change the fields. The
// length is the struct's full size, padding included.
//
// Examples:
//
//	len(Bytes(&h)) == unsafe.Sizeof(Header{})
func Bytes(p *Header) []byte {
	panic("not implemented")
}
