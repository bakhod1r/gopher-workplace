// Package cancelcascade — Gopher Workplace challenge.
package cancelcascade

import "sync"

// Stack holds the process's shutdown steps. Components register a cleanup as
// they start up, and each one may depend on everything registered before it: the
// writer needs the connection pool, the pool needs the metrics exporter that
// reports its stats.
//
// So shutdown runs in the reverse of start-up order — last registered, first
// closed — exactly like a stack of defers. Closing the pool before flushing the
// writer loses the writes and logs an error nobody can act on.
type Stack struct {
	mu    sync.Mutex
	steps []func()
}

// Push registers a cleanup step.
func (s *Stack) Push(step func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.steps = append(s.steps, step)
}

// Len reports how many steps are registered.
func (s *Stack) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.steps)
}

// Shutdown runs every registered step, most recently registered first, and
// clears the stack.
//
// Examples:
//
//	Push(exporter); Push(pool); Push(writer); Shutdown()  => writer, pool, exporter
func (s *Stack) Shutdown() {
	s.mu.Lock()
	steps := s.steps
	s.steps = nil
	s.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	for _, step := range steps {
		step()
	}
	// CHANGE CODE ABOVE THIS LINE
}
