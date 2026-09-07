// Package heartbeatpool — Gopher Workplace challenge.
package heartbeatpool

import "sync"

// Beat is one liveness report from a monitored node.
type Beat struct {
	Node int
	Seq  int
}

// Pool runs one reporter goroutine per node. Reporters push beats into a shared
// channel that the health service drains. When the service stops draining —
// during a restart, or because it hit an error and walked away — Stop must
// still take the whole pool down and return.
type Pool struct {
	beats chan Beat
	done  chan struct{}
	wg    sync.WaitGroup
	once  sync.Once
}

// NewPool starts one reporter for each of nodes, each emitting perNode beats.
func NewPool(nodes, perNode int) *Pool {
	p := &Pool{
		beats: make(chan Beat),
		done:  make(chan struct{}),
	}
	for node := 0; node < nodes; node++ {
		p.wg.Add(1)
		go p.report(node, perNode)
	}
	return p
}

// Beats returns the stream of heartbeats. It is closed once every reporter has
// exited and Stop has been called.
func (p *Pool) Beats() <-chan Beat { return p.beats }

// report emits perNode beats for one node and exits — either when it runs out
// of beats, or when the pool is stopped, whichever comes first.
func (p *Pool) report(node, perNode int) {
	defer p.wg.Done()
	for seq := 0; seq < perNode; seq++ {
		b := Beat{Node: node, Seq: seq}
		// CHANGE CODE BELOW THIS LINE
		select {
		case <-p.done:
			return
		default:
		}
		p.beats <- b
		// CHANGE CODE ABOVE THIS LINE
	}
}

// Stop tears the pool down: every reporter exits, and Beats is closed. It is
// safe to call more than once, and it must return even if nobody is draining.
//
// Examples:
//
//	p := NewPool(64, 1000); p.Stop()  => returns; every reporter has exited
func (p *Pool) Stop() {
	p.once.Do(func() {
		close(p.done)
		p.wg.Wait()
		close(p.beats)
	})
}
