// Package workerleakbug — Gopher Workplace challenge.
package workerleakbug

import "sync"

// Pool runs jobs on a fixed set of worker goroutines. Stop shuts the workers
// down and waits for them; a pool that is never stopped leaks its goroutines
// for the lifetime of the process.
type Pool struct {
	in      chan int
	wg      sync.WaitGroup
	mu      sync.Mutex
	results []int
	stopped bool
}

// NewPool starts workers goroutines, each applying fn to every job it takes.
//
// Examples:
//
//	p := NewPool(2, func(n int) int { return n * 2 })
func NewPool(workers int, fn func(int) int) *Pool {
	if workers < 1 {
		workers = 1
	}
	p := &Pool{in: make(chan int)}
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for j := range p.in {
				v := fn(j)
				p.mu.Lock()
				p.results = append(p.results, v)
				p.mu.Unlock()
			}
		}()
	}
	return p
}

// Submit queues a job. It blocks until a worker takes it.
func (p *Pool) Submit(j int) { p.in <- j }

// Stop shuts the workers down, waits for them to finish, and returns every
// result. It must return; a worker still ranging over the job channel never
// exits.
//
// Examples:
//
//	p := NewPool(2, f); p.Submit(1); p.Stop() => []int{f(1)}
func (p *Pool) Stop() []int {
	// CHANGE CODE BELOW THIS LINE
	p.stopped = true
	// CHANGE CODE ABOVE THIS LINE
	p.wg.Wait()
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]int(nil), p.results...)
}
