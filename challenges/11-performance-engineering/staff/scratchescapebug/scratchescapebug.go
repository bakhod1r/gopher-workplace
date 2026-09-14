// Package scratchescapebug — Gopher Workplace challenge.
package scratchescapebug

import "strconv"

// AppendLabel renders "<prefix>-<id>" into dst and returns the extended slice.
// The caller owns dst and reuses it across records, so a hot loop that passes
// the same buffer back in allocates nothing at all.
//
// Examples:
//
//	AppendLabel(buf[:0], "req", 7) => "req-7"
func AppendLabel(dst []byte, prefix string, id int) []byte {
	// CHANGE CODE BELOW THIS LINE
	out := make([]byte, 0, len(prefix)+12)
	// CHANGE CODE ABOVE THIS LINE
	out = append(out, prefix...)
	out = append(out, '-')
	out = strconv.AppendInt(out, int64(id), 10)
	return out
}
