// Package decoratepassthroughbug — Gopher Workplace challenge.
package decoratepassthroughbug

import "io"

// Flusher is implemented by writers that buffer and need a final Flush.
type Flusher interface {
	Flush() error
}

// Counter decorates a writer, counting the bytes that pass through it.
//
// It must stay transparent: whatever the wrapped writer can do, code holding the
// Counter must still be able to ask for. A wrapped writer that buffers has to be
// flushable through the decorator, or its tail is silently lost — and the loss
// grows with the payload, since only the last partial buffer goes missing.
//
// Counter.Write is on the shipping path and must not allocate.
type Counter struct {
	W     io.Writer
	Bytes int64
}

// Write implements io.Writer.
func (c *Counter) Write(p []byte) (int, error) {
	n, err := c.W.Write(p)
	c.Bytes += int64(n)
	return n, err
}

// Flush implements Flusher.
//
// It forwards to the wrapped writer when that writer can flush, and reports
// success when it cannot.
//
// Examples:
//
//	c := &Counter{W: bufio.NewWriter(f)}; c.Flush() => flushes f
//	c := &Counter{W: &bytes.Buffer{}};    c.Flush() => nil
func (c *Counter) Flush() error {
	// CHANGE CODE BELOW THIS LINE
	if _, ok := c.W.(Flusher); ok {
		return nil
	}
	return nil
	// CHANGE CODE ABOVE THIS LINE
}
