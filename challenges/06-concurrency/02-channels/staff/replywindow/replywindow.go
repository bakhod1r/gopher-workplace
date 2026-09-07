// Package replywindow — Gopher Workplace challenge.
package replywindow

import (
	"sync"
	"time"
)

// request is one lookup handed to the broker's worker.
type request struct {
	key   int
	reply chan int
}

// Broker serialises lookups through a single worker goroutine. Callers give up
// after their own timeout — that is normal under load — and a caller that has
// given up is gone for good: nobody will ever read its reply.
type Broker struct {
	reqs chan request
	work time.Duration
	stop chan struct{}
	wg   sync.WaitGroup
	once sync.Once
}

// NewBroker starts a broker whose worker takes work per lookup.
func NewBroker(work time.Duration) *Broker {
	b := &Broker{
		reqs: make(chan request),
		work: work,
		stop: make(chan struct{}),
	}
	b.wg.Add(1)
	go b.serve()
	return b
}

// serve answers one request at a time until the broker is stopped.
func (b *Broker) serve() {
	defer b.wg.Done()
	for {
		select {
		case r := <-b.reqs:
			time.Sleep(b.work)
			r.reply <- r.key * 2
		case <-b.stop:
			return
		}
	}
}

// Ask performs one lookup, giving up after timeout. The bool reports whether an
// answer arrived in time.
//
// A caller that times out must not wedge the broker: the next caller still gets
// served.
//
// Examples:
//
//	b.Ask(21, time.Second)  => 42, true
//	b.Ask(21, time.Nanosecond)  => 0, false — and the broker stays healthy
func (b *Broker) Ask(key int, timeout time.Duration) (int, bool) {
	// CHANGE CODE BELOW THIS LINE
	reply := make(chan int)
	// CHANGE CODE ABOVE THIS LINE

	deadline := time.NewTimer(timeout)
	defer deadline.Stop()

	select {
	case b.reqs <- request{key: key, reply: reply}:
	case <-deadline.C:
		return 0, false
	case <-b.stop:
		return 0, false
	}

	select {
	case v := <-reply:
		return v, true
	case <-deadline.C:
		return 0, false
	}
}

// Stop shuts the broker down. It is safe to call more than once.
func (b *Broker) Stop() {
	b.once.Do(func() {
		close(b.stop)
		b.wg.Wait()
	})
}
