// Package semaphorefairbug — Gopher Workplace challenge.
package semaphorefairbug

import "sync"

// Limiter caps how many tasks run at once. Every acquire must be balanced by
// exactly one release, including on the paths where the task fails — a permit
// released twice raises the effective limit for the rest of the process.
type Limiter struct {
	mu    sync.Mutex
	free  *sync.Cond
	limit int
	cur   int
	peak  int
}

// NewLimiter builds a limiter allowing limit concurrent tasks.
//
// Examples:
//
//	NewLimiter(4).Limit() => 4
func NewLimiter(limit int) *Limiter {
	l := &Limiter{limit: limit}
	l.free = sync.NewCond(&l.mu)
	return l
}

// Limit reports the configured concurrency limit.
func (l *Limiter) Limit() int { return l.limit }

// InFlight reports how many permits are currently taken. At rest it is zero;
// a negative value means more permits were released than acquired.
func (l *Limiter) InFlight() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.cur
}

// Peak reports the highest number of tasks ever in flight at once.
func (l *Limiter) Peak() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.peak
}

func (l *Limiter) acquire() {
	l.mu.Lock()
	for l.cur >= l.limit {
		l.free.Wait()
	}
	l.cur++
	l.peak = max(l.peak, l.cur)
	l.mu.Unlock()
}

func (l *Limiter) release() {
	l.mu.Lock()
	l.cur--
	l.free.Signal()
	l.mu.Unlock()
}

// Do runs f under the limit and returns whatever f returns.
//
// Examples:
//
//	NewLimiter(1).Do(func() error { return nil })     => nil
//	l := NewLimiter(1); l.Do(fails); l.InFlight()     => 0
//	l := NewLimiter(2); l.Do(ok); l.Peak()            => 1
func (l *Limiter) Do(f func() error) error {
	l.acquire()
	err := f()
	if err != nil {
		// CHANGE CODE BELOW THIS LINE
		l.release()
		l.release()
		// CHANGE CODE ABOVE THIS LINE
		return err
	}
	l.release()
	return nil
}

// RunAll runs every task under the limit, concurrently, and returns how many
// returned an error.
//
// Examples:
//
//	NewLimiter(2).RunAll([]func() error{ok, ok}) => 0
func (l *Limiter) RunAll(tasks []func() error) int {
	var mu sync.Mutex
	failed := 0
	var wg sync.WaitGroup
	for _, t := range tasks {
		wg.Add(1)
		go func(t func() error) {
			defer wg.Done()
			if err := l.Do(t); err != nil {
				mu.Lock()
				failed++
				mu.Unlock()
			}
		}(t)
	}
	wg.Wait()
	return failed
}
