// Package facadepartialbug — Gopher Workplace challenge.
package facadepartialbug

import "fmt"

// Account is the state the provisioning steps act on.
type Account struct {
	// Quota is the resource budget the steps adjust.
	Quota int
	// Log records every applied and undone step, in the order it happened.
	Log []string
}

// Step is one subsystem call plus the compensating call that reverses it.
type Step struct {
	// Name identifies the step in error messages.
	Name string
	// Apply performs the step.
	Apply func(*Account) error
	// Undo reverses a previously applied step.
	Undo func(*Account)
}

// Provisioner is the facade over a sequence of subsystem steps. It presents the
// whole sequence as one all-or-nothing operation.
type Provisioner struct {
	steps []Step
}

// NewProvisioner builds a Provisioner that applies steps in the given order.
func NewProvisioner(steps ...Step) *Provisioner {
	return &Provisioner{steps: steps}
}

// Run applies every step to acct in order.
//
// If a step fails, Run rolls back: every step that already succeeded is undone,
// and the account is left exactly as Run found it. The steps are not
// independent — a later step builds on the state an earlier one produced — so
// undoing them out of order does not restore the original state.
//
// Run returns the failure wrapped as "facadepartialbug: <step name>: <error>".
// The failing step is not undone: it did not apply.
//
// Examples:
//
//	Run over grant(+10), triple(*3)              => nil, Quota 30
//	Run over grant(+10), triple(*3), boom        => error, Quota back to 0
func (p *Provisioner) Run(acct *Account) error {
	for i, step := range p.steps {
		if err := step.Apply(acct); err != nil {
			// CHANGE CODE BELOW THIS LINE
			for _, done := range p.steps[:i] {
				done.Undo(acct)
			}
			// CHANGE CODE ABOVE THIS LINE
			return fmt.Errorf("facadepartialbug: %s: %w", step.Name, err)
		}
	}
	return nil
}
