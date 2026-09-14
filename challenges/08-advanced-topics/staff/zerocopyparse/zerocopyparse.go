// Package zerocopyparse — Gopher Workplace challenge.
package zerocopyparse

import "bytes"

// Field is one parsed "key=value" pair.
type Field struct {
	Key   []byte
	Value []byte
}

// Parse splits line at its first '=' into a key and a value.
//
// line is a view into a read buffer the caller reuses for the next record, so
// the returned field must own its bytes: a later write to line must not change
// it. Both parts share one copy of the line, so a parse costs at most one
// allocation however long the line is. A line without '=' reports false.
//
// Examples:
//
//	Parse([]byte("host=db1")) => {host db1}, true
func Parse(line []byte) (Field, bool) {
	i := bytes.IndexByte(line, '=')
	if i < 0 {
		return Field{}, false
	}
	// CHANGE CODE BELOW THIS LINE
	own := line
	// CHANGE CODE ABOVE THIS LINE
	return Field{Key: own[:i:i], Value: own[i+1:]}, true
}
