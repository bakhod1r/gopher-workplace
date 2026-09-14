// Package stringbuildergrowbug — Gopher Workplace challenge.
package stringbuildergrowbug

import "strings"

// Record is one log line's worth of fields, joined into a single string by the
// encoder before it is written to the transport.
type Record struct {
	Fields []string
}

// SizeOf reports the exact number of bytes Join will write for these fields:
// every field plus one separator between neighbours.
//
// Examples:
//
//	SizeOf([]string{"a", "bb"})  => 4
//	SizeOf([]string{"abc"})      => 3
//	SizeOf(nil)                  => 0
func SizeOf(fields []string) int {
	if len(fields) == 0 {
		return 0
	}
	n := len(fields) - 1
	for _, f := range fields {
		n += len(f)
	}
	return n
}

// Join concatenates the fields with sep between them. The encoder runs on
// every log line, so the builder is meant to reserve its final size once and
// then never reallocate.
//
// Examples:
//
//	Join([]string{"a", "b", "c"}, '|') => "a|b|c"
//	Join([]string{"solo"}, '|')        => "solo"
//	Join(nil, '|')                     => ""
func Join(fields []string, sep byte) string {
	if len(fields) == 0 {
		return ""
	}
	var b strings.Builder
	// CHANGE CODE BELOW THIS LINE
	b.Grow(len(fields))
	// CHANGE CODE ABOVE THIS LINE
	for i, f := range fields {
		if i > 0 {
			b.WriteByte(sep)
		}
		b.WriteString(f)
	}
	return b.String()
}

// Encode joins a record's fields with a comma.
//
// Examples:
//
//	Encode(Record{Fields: []string{"x", "y"}}) => "x,y"
func Encode(r Record) string { return Join(r.Fields, ',') }
