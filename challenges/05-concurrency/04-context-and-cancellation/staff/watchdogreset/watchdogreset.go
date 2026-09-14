// Package watchdogreset — Gopher Workplace challenge.
package watchdogreset

import (
	"context"
	"sync"
	"time"
)

// Watchdog kills a streaming connection that has gone quiet. "Quiet" means no
// heartbeat for idle — the point is to detect a peer that has silently vanished,
// which TCP alone will not tell us about for many minutes.
//
// A connection that keeps heartbeating is healthy no matter how long it has been
// open: long-lived streams are the normal case, and killing one that is still
// talking drops the customer's tail -f mid-line.
type Watchdog struct {
	idle time.Duration

	mu     sync.Mutex
	timer  *time.Timer
	ctx    context.Context
	cancel context.CancelFunc
}

// NewWatchdog starts a watchdog over parent that fires after idle without a
// heartbeat.
func NewWatchdog(parent context.Context, idle time.Duration) *Watchdog {
	ctx, cancel := context.WithCancel(parent)
	w := &Watchdog{idle: idle, ctx: ctx, cancel: cancel}
	w.timer = time.AfterFunc(idle, cancel)
	return w
}

// Context ends when the connection has been quiet for too long, or when the
// parent ends.
func (w *Watchdog) Context() context.Context { return w.ctx }

// Stop releases the watchdog.
func (w *Watchdog) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.timer.Stop()
	w.cancel()
}

// Heartbeat records that the peer is still talking.
//
// Examples:
//
//	heartbeats every idle/4  => the connection stays alive indefinitely
func (w *Watchdog) Heartbeat() {
	w.mu.Lock()
	defer w.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	// The peer is alive; nothing to do until it goes quiet.
	_ = w.idle
	// CHANGE CODE ABOVE THIS LINE
}
