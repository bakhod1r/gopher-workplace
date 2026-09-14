// Package workerleakbug — Gopher Workplace challenge.
package workerleakbug

import "sync"

// Pool runs jobs on a fixed set of worker goroutines.
type Pool struct {
	jobs chan func()
	wg   sync.WaitGroup
}

// NewPool starts n workers. n < 1 is treated as 1.
func NewPool(n int) *Pool {
	if n < 1 {
		n = 1
	}
	p := &Pool{jobs: make(chan func())}
	p.wg.Add(n)
	for i := 0; i < n; i++ {
		go p.worker()
	}
	return p
}

func (p *Pool) worker() {
	defer p.wg.Done()
	for {
		// CHANGE CODE BELOW THIS LINE
		job := <-p.jobs
		job()
		// CHANGE CODE ABOVE THIS LINE
	}
}

// Submit queues one job. It blocks until a worker takes it.
func (p *Pool) Submit(job func()) { p.jobs <- job }

// Stop closes the queue and waits for every worker to finish and exit.
func (p *Pool) Stop() {
	close(p.jobs)
	p.wg.Wait()
}
