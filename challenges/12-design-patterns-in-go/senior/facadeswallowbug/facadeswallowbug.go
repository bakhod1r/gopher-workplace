// Package facadeswallowbug — Gopher Workplace challenge.
package facadeswallowbug

import "fmt"

// Subsystem is one component the facade drives.
type Subsystem interface {
	// Name identifies the subsystem in log lines and error messages.
	Name() string
	// Do performs the job.
	Do(job string) error
}

// SubsystemFunc adapts a name and a function to Subsystem.
type SubsystemFunc struct {
	N string
	F func(job string) error
}

// Name implements Subsystem.
func (s SubsystemFunc) Name() string { return s.N }

// Do implements Subsystem.
func (s SubsystemFunc) Do(job string) error { return s.F(job) }

// Checkout is the facade over the subsystems that make up an order.
type Checkout struct {
	subs []Subsystem
	log  []string
}

// NewCheckout builds a Checkout that drives subs in the given order.
func NewCheckout(subs ...Subsystem) *Checkout {
	return &Checkout{subs: subs}
}

// Log returns the diagnostic lines recorded so far, oldest first.
func (c *Checkout) Log() []string { return c.log }

// Place drives every subsystem in order with the same job.
//
// A subsystem failure ends the order: the failure is recorded in the log as
// "<name> failed: <error>" for diagnostics, no later subsystem runs, and Place
// reports the failure to its caller wrapped as
// "facadeswallowbug: <name>: <error>" with the cause still reachable through
// errors.Is. Logging is not reporting — the caller must not be told an order
// succeeded when a subsystem refused it.
//
// Place returns nil only when every subsystem succeeded.
//
// Examples:
//
//	NewCheckout(inventory, payment).Place("order-1")   => nil when both succeed
//	payment returns ErrDeclined                        => error, shipping not called
func (c *Checkout) Place(job string) error {
	for _, sub := range c.subs {
		if err := sub.Do(job); err != nil {
			// CHANGE CODE BELOW THIS LINE
			c.log = append(c.log, fmt.Sprintf("%s failed: %v", sub.Name(), err))
			break
			// CHANGE CODE ABOVE THIS LINE
		}
		c.log = append(c.log, fmt.Sprintf("%s ok", sub.Name()))
	}
	return nil
}
