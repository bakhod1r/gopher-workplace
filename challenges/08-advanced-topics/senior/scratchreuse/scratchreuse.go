// Package scratchreuse — Gopher Workplace challenge.
package scratchreuse

import (
	"strings"
	"sync"
)

var pool = sync.Pool{New: func() any { return new(strings.Builder) }}

// Render joins rows with newlines using a pooled scratch buffer.
//
// The buffer is borrowed for the duration of the call and returned when it
// is done. A buffer coming out of the pool has whatever the previous borrower
// left in it.
//
// Examples:
//
//	Render([]string{"a", "b"}) => "a\nb\n"
func Render(rows []string) string {
	// CHANGE CODE BELOW THIS LINE
	b := pool.Get().(*strings.Builder)
	defer pool.Put(b)
	for _, r := range rows {
		b.WriteString(r)
		b.WriteByte('\n')
	}
	return b.String()
	// CHANGE CODE ABOVE THIS LINE
}
