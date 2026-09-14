// Package stringbuildergrowbug — Gopher Workplace challenge.
package stringbuildergrowbug

import "strings"

// Join renders the frames of a stack as "frame;frame;frame". The output size
// is known before the loop starts, so the builder reserves it once and the
// whole call allocates exactly once however deep the stack is.
//
// Examples:
//
//	Join(["a" "b"]) => "a;b"
func Join(frames []string) string {
	n := 0
	for _, f := range frames {
		n += len(f) + 1
	}
	if n > 0 {
		n--
	}
	var sb strings.Builder
	// CHANGE CODE BELOW THIS LINE
	// CHANGE CODE ABOVE THIS LINE
	for i, f := range frames {
		if i > 0 {
			sb.WriteByte(';')
		}
		sb.WriteString(f)
	}
	return sb.String()
}
