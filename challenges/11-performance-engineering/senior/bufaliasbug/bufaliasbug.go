// Package bufaliasbug — Gopher Workplace challenge.
package bufaliasbug

// Formatter renders short records into one reusable scratch buffer, so the hot
// path does not allocate a buffer per record.
type Formatter struct {
	scratch []byte
}

// Format renders "key=value" and returns it. The returned bytes belong to the
// caller: a later Format must not change what an earlier one handed back. The
// scratch buffer itself is still reused across calls.
//
// Examples:
//
//	Format("a","1") => "a=1"
func (f *Formatter) Format(key, value string) []byte {
	f.scratch = f.scratch[:0]
	f.scratch = append(f.scratch, key...)
	f.scratch = append(f.scratch, '=')
	f.scratch = append(f.scratch, value...)
	// CHANGE CODE BELOW THIS LINE
	return f.scratch
	// CHANGE CODE ABOVE THIS LINE
}
