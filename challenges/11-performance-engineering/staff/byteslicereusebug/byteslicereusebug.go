// Package byteslicereusebug — Gopher Workplace challenge.
package byteslicereusebug

import "strconv"

// Encode renders each id into a record and returns all of them. The scratch
// buffer is reused across ids so the loop does not allocate a buffer per
// record, but each returned record must be independent of the others.
//
// Examples:
//
//	Encode([1 2]) => ["id-1" "id-2"]
func Encode(ids []int) [][]byte {
	out := make([][]byte, 0, len(ids))
	scratch := make([]byte, 0, 32)
	for _, id := range ids {
		scratch = scratch[:0]
		scratch = append(scratch, "id-"...)
		scratch = strconv.AppendInt(scratch, int64(id), 10)
		// CHANGE CODE BELOW THIS LINE
		out = append(out, scratch)
		// CHANGE CODE ABOVE THIS LINE
	}
	return out
}
