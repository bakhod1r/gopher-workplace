// Package facadeerrwrap — Gopher Workplace challenge.
package facadeerrwrap

// Subsystem is one component the facade drives.
type Subsystem interface {
	// Name identifies the subsystem in error messages.
	Name() string
	// Do performs the job, reporting its own failure in its own vocabulary.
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

// Pipeline is the facade over an ordered list of subsystems.
type Pipeline struct {
	subs []Subsystem
}

// NewPipeline builds a Pipeline that runs subs in the given order.
func NewPipeline(subs ...Subsystem) *Pipeline {
	return &Pipeline{subs: subs}
}

// Run drives every subsystem in order with the same job.
//
// A subsystem reports failure in its own vocabulary ("connection refused"),
// which tells the caller nothing about where the failure happened. Run adds
// that context: the first failing subsystem aborts the run and Run returns an
// error whose message is
//
//	facadeerrwrap: <subsystem name>: <the subsystem's error>
//
// The subsystem's own error must stay reachable, so errors.Is and errors.As
// still find it in the returned error. No later subsystem runs.
//
// Run reports nil when every subsystem succeeded.
//
// Examples:
//
//	NewPipeline(ok, ok).Run("j")            => nil
//	NewPipeline(ok, boom, ok).Run("j")      => "facadeerrwrap: payment: card declined"
//	errors.Is(err, ErrDeclined)             => true
func (p *Pipeline) Run(job string) error {
	// TODO(candidate): run the subsystems in order, wrapping the first failure.
	panic("not implemented")
}

// Names lists the subsystem names in run order.
//
// Examples:
//
//	NewPipeline(a, b).Names()  =>  ["a", "b"]
func (p *Pipeline) Names() []string {
	// TODO(candidate): collect the name of each subsystem, in order.
	panic("not implemented")
}
