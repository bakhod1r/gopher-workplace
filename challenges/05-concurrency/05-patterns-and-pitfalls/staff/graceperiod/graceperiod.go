// Package graceperiod — Gopher Workplace challenge.
package graceperiod

import (
	"errors"
	"sync"
	"time"
)

// ErrDrainTimeout is returned when the grace period expires with work still in
// flight.
var ErrDrainTimeout = errors.New("graceperiod: drain did not finish in time")

// Server runs request handlers. Shutdown drains them so in-flight requests get
// their responses — but the orchestrator's grace period is finite: if this
// process has not exited by then it is killed with SIGKILL, which drops *every*
// in-flight request instead of the one that was stuck.
//
// So the drain is bounded: wait up to grace, then give up and report it, leaving
// the caller to exit deliberately.
type Server struct {
	wg   sync.WaitGroup
	stop chan struct{}
	once sync.Once
}

// NewServer returns a running server.
func NewServer() *Server {
	return &Server{stop: make(chan struct{})}
}

// Handle starts one request handler.
func (s *Server) Handle(h func(stop <-chan struct{})) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		h(s.stop)
	}()
}

// Shutdown stops accepting work and waits up to grace for the handlers to
// finish. It reports ErrDrainTimeout if any were still running when the grace
// period expired.
//
// Examples:
//
//	handlers finish quickly  => nil
//	one handler is stuck     => ErrDrainTimeout after about grace
func (s *Server) Shutdown(grace time.Duration) error {
	s.once.Do(func() { close(s.stop) })

	// CHANGE CODE BELOW THIS LINE
	s.wg.Wait()

	return nil
	// CHANGE CODE ABOVE THIS LINE
}
