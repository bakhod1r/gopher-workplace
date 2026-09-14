// Package shutdownwait — Gopher Workplace challenge.
package shutdownwait

import (
	"context"
	"sync"
)

// Writer batches records and flushes them to durable storage. Records that have
// been accepted are the service's promise: they are already acknowledged to the
// client, so losing them on shutdown is data loss, not a dropped request.
//
// Stop is what the process calls on its way out. When it returns, the caller
// exits the process — so it must not return while a flush is still in flight.
type Writer struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu      sync.Mutex
	flushed int
}

// NewWriter returns a running writer.
func NewWriter() *Writer {
	ctx, cancel := context.WithCancel(context.Background())
	return &Writer{ctx: ctx, cancel: cancel}
}

// Accept takes a record and flushes it in the background.
func (w *Writer) Accept(flush func(ctx context.Context)) {
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()

		flush(w.ctx)

		w.mu.Lock()
		w.flushed++
		w.mu.Unlock()
	}()
}

// Flushed reports how many accepted records reached storage.
func (w *Writer) Flushed() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.flushed
}

// Stop shuts the writer down. It returns once every accepted record has been
// flushed.
//
// Examples:
//
//	w.Accept(slowFlush); w.Stop(); w.Flushed()  => 1
func (w *Writer) Stop() {
	// CHANGE CODE BELOW THIS LINE
	w.cancel()
	// CHANGE CODE ABOVE THIS LINE
}
