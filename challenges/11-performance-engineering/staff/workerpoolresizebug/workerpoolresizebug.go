// Package workerpoolresizebug — Gopher Workplace challenge.
package workerpoolresizebug

import "sync"

// generation is one batch of workers, stopped together.
type generation struct {
	stop chan struct{}
	wg   sync.WaitGroup
}

// Pool runs submitted jobs on a fixed number of workers. The size is tuned at
// runtime as load changes, so a resize must retire the whole current
// generation of workers before starting the next one — otherwise the pool's
// concurrency only ever grows and the retired goroutines are never reclaimed.
type Pool struct {
	jobs chan func()

	mu   sync.Mutex
	gen  *generation
	size int

	wg sync.WaitGroup // every worker of every generation
}

// New returns a Pool running n workers. n must be positive.
func New(n int) *Pool {
	p := &Pool{jobs: make(chan func()), gen: &generation{stop: make(chan struct{})}}
	p.mu.Lock()
	p.size = n
	p.startLocked(n)
	p.mu.Unlock()
	return p
}

// startLocked starts n workers in the current generation.
func (p *Pool) startLocked(n int) {
	g := p.gen
	for i := 0; i < n; i++ {
		p.wg.Add(1)
		g.wg.Add(1)
		go func() {
			defer p.wg.Done()
			defer g.wg.Done()
			for {
				select {
				case <-g.stop:
					return
				case job := <-p.jobs:
					job()
				}
			}
		}()
	}
}

// retireLocked stops the current generation and returns once each of its
// workers has left.
func (p *Pool) retireLocked() {
	close(p.gen.stop)
	p.gen.wg.Wait()
}

// Submit runs f on one of the pool's workers, blocking until a worker takes
// it.
func (p *Pool) Submit(f func()) { p.jobs <- f }

// Size reports the configured worker count.
func (p *Pool) Size() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.size
}

// Resize retires the current generation of workers and runs n from now on. n
// must be positive.
//
// Examples:
//
//	New(8); Resize(2) => two workers running, the original eight retired
func (p *Pool) Resize(n int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	// CHANGE CODE BELOW THIS LINE
	p.gen = &generation{stop: make(chan struct{})}
	// CHANGE CODE ABOVE THIS LINE
	p.size = n
	p.startLocked(n)
}

// Close retires every worker the pool has ever started and returns once they
// have all stopped.
func (p *Pool) Close() {
	p.mu.Lock()
	close(p.gen.stop)
	p.mu.Unlock()
	p.wg.Wait()
}
