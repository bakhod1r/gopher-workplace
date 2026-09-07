// Package poolzero — Gopher Workplace challenge.
package poolzero

import (
	"strconv"
	"sync"
)

// Encoder renders id lists into the wire format used by the audit log. The
// encoding is on the hot path, so the scratch buffers are pooled instead of
// allocated per call.
//
// A pooled buffer is shared across requests over time: whatever one request
// leaves in it, the next request gets. In an audit log that is not merely a
// formatting bug — it is one tenant's ids appearing in another tenant's record.
type Encoder struct {
	pool sync.Pool
}

// NewEncoder returns an encoder with an empty buffer pool.
func NewEncoder() *Encoder {
	return &Encoder{
		pool: sync.Pool{New: func() any {
			b := make([]byte, 0, 64)
			return &b
		}},
	}
}

// Encode renders ids as "1,2,3".
//
// Examples:
//
//	e.Encode([]int{1, 2}); e.Encode([]int{3})  => "1,2" then "3"
func (e *Encoder) Encode(ids []int) string {
	p := e.pool.Get().(*[]byte)
	defer e.pool.Put(p)

	// CHANGE CODE BELOW THIS LINE
	buf := *p
	// CHANGE CODE ABOVE THIS LINE

	for i, id := range ids {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = strconv.AppendInt(buf, int64(id), 10)
	}
	*p = buf

	return string(buf)
}
