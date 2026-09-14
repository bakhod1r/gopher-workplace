// Package workerpoolresizebug — Gopher Workplace challenge.
package workerpoolresizebug

import (
	"sync"
	"sync/atomic"
)

// Pool is a worker pool whose size can be changed at runtime by the autoscaler.
// Resizing must leave exactly the requested number of workers running, so the
// pool's concurrency stays the thing that was asked for.
type Pool struct {
	mu      sync.Mutex
	workers []chan struct{} // one stop channel per running worker
	wg      sync.WaitGroup

	jobs chan func()
	live atomic.Int64
	done atomic.Int64
}

// NewPool returns a pool with no workers and a job queue of the given depth.
//
// Examples:
//
//	NewPool(4).Live() => 0
func NewPool(queue int) *Pool {
	if queue < 1 {
		queue = 1
	}
	return &Pool{jobs: make(chan func(), queue)}
}

// Live reports how many worker goroutines are currently running. After a
// Resize it must equal the requested size.
func (p *Pool) Live() int64 { return p.live.Load() }

// Done reports how many jobs have been executed.
func (p *Pool) Done() int64 { return p.done.Load() }

// Submit queues a job. It blocks when the queue is full.
//
// Examples:
//
//	p := NewPool(1); p.Resize(1); p.Submit(func() {}) => the job runs on a worker
func (p *Pool) Submit(job func()) { p.jobs <- job }

// Resize makes the pool run exactly n workers. n below 0 is treated as 0.
//
// Examples:
//
//	p := NewPool(1); p.Resize(3); p.Live() => 3
//	p := NewPool(1); p.Resize(3); p.Resize(1); p.Live() => 1
func (p *Pool) Resize(n int) {
	if n < 0 {
		n = 0
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	p.workers = p.workers[:0]
	// CHANGE CODE ABOVE THIS LINE

	for i := 0; i < n; i++ {
		stop := make(chan struct{})
		p.workers = append(p.workers, stop)
		p.wg.Add(1)
		p.live.Add(1)
		go p.run(stop)
	}
}

// Shutdown stops every worker and waits for them to exit.
//
// Examples:
//
//	p := NewPool(1); p.Resize(2); p.Shutdown(); p.Live() => 0
func (p *Pool) Shutdown() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stopAll()
}

// stopAll signals every running worker to exit and waits for all of them.
// The caller must hold p.mu.
func (p *Pool) stopAll() {
	for _, stop := range p.workers {
		close(stop)
	}
	p.workers = p.workers[:0]
	p.wg.Wait()
}

func (p *Pool) run(stop chan struct{}) {
	defer p.wg.Done()
	defer p.live.Add(-1)
	for {
		select {
		case <-stop:
			return
		case job := <-p.jobs:
			job()
			p.done.Add(1)
		}
	}
}
