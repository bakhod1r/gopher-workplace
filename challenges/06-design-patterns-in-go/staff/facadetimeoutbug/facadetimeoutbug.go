// Package facadetimeoutbug — Gopher Workplace challenge.
package facadetimeoutbug

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Service is one subsystem the gateway drives.
type Service interface {
	// Name identifies the subsystem in error messages.
	Name() string
	// Call performs the subsystem's work, honouring the context it is given.
	Call(ctx context.Context) error
}

// ServiceFunc adapts a name and a function to Service.
type ServiceFunc struct {
	N string
	F func(ctx context.Context) error
}

// Name implements Service.
func (s ServiceFunc) Name() string { return s.N }

// Call implements Service.
func (s ServiceFunc) Call(ctx context.Context) error { return s.F(ctx) }

// Gateway is the facade over the subsystems that make up one request.
type Gateway struct {
	perCall  time.Duration
	services []Service
}

// NewGateway builds a Gateway that gives each subsystem at most perCall to answer.
func NewGateway(perCall time.Duration, services ...Service) *Gateway {
	return &Gateway{perCall: perCall, services: services}
}

// Run drives every subsystem in order, giving each its own budget of perCall.
//
// A subsystem that overruns its budget is abandoned and the next one is still
// tried: one wedged dependency degrades the response, it does not hold the whole
// request open. The failures are joined in subsystem order, each wrapped as
// "facadetimeoutbug: <name>: <error>", with the cause — a subsystem's own error,
// or context.DeadlineExceeded for an overrun — still reachable through errors.Is.
//
// A caller-supplied deadline on ctx still applies: no subsystem may be given more
// time than the caller is willing to wait.
//
// Run returns nil only when every subsystem answered inside its budget.
//
// Examples:
//
//	NewGateway(200*time.Millisecond, auth, quota).Run(ctx)  => nil when both answer
//	quota wedges                                            => error naming quota,
//	                                                           after ~200ms, and the
//	                                                           subsystems after it
//	                                                           still ran
func (g *Gateway) Run(ctx context.Context) error {
	errs := make([]error, len(g.services))

	for i, s := range g.services {
		// CHANGE CODE BELOW THIS LINE
		callCtx, cancel := context.WithCancel(ctx)
		// CHANGE CODE ABOVE THIS LINE

		if err := s.Call(callCtx); err != nil {
			errs[i] = fmt.Errorf("facadetimeoutbug: %s: %w", s.Name(), err)
		}
		cancel()
	}

	return errors.Join(errs...)
}
