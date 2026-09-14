// Package bufferpool — Gopher Workplace challenge.
package bufferpool

import "sync"

// Encoder renders log records into wire frames. Rendering happens on every log
// line, so the scratch space is pooled rather than allocated per call.
type Encoder struct {
	pool sync.Pool
	once sync.Once
}

func (e *Encoder) init() {
	e.once.Do(func() {
		e.pool.New = func() any {
			buf := make([]byte, 0, 256)
			return &buf
		}
	})
}

// Encode renders one record into a wire frame. The returned frame belongs to
// the caller: it stays valid and unchanged however many other records are
// encoded afterwards.
//
// Examples:
//
//	Encode("hello")  => []byte("<hello>")
//	Encode("")       => []byte("<>")
func (e *Encoder) Encode(record string) []byte {
	e.init()

	buf := e.pool.Get().(*[]byte)
	*buf = (*buf)[:0]
	*buf = append(*buf, '<')
	*buf = append(*buf, record...)
	*buf = append(*buf, '>')

	// CHANGE CODE BELOW THIS LINE
	e.pool.Put(buf)
	return *buf
	// CHANGE CODE ABOVE THIS LINE
}
