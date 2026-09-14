// Package proxylazy — Gopher Workplace challenge.
package proxylazy

// Report is the expensive subject. Building one costs a full table scan, so it
// must not be built until somebody actually asks for it.
type Report struct {
	Title string
	Rows  int
}

// Lazy is a virtual proxy for a Report: it holds the recipe for building the
// subject and defers construction until the first use.
type Lazy struct {
	// TODO(candidate): add the fields the proxy needs.
}

// NewLazy returns a proxy that will build its Report with build, on demand.
// NewLazy itself must not call build.
//
// Example:
//
//	l := NewLazy(func() (*Report, error) { return &Report{Title: "q3", Rows: 12}, nil })
//	l.Built()   => false
func NewLazy(build func() (*Report, error)) *Lazy {
	// TODO(candidate): remember build; do not run it.
	panic("not implemented")
}

// Get returns the Report, building it on the first successful call and returning
// the very same *Report on every later call.
//
// If build fails, the error is returned and nothing is remembered: the next Get
// tries again. Once a build has succeeded, build is never called again.
//
// Examples:
//
//	l.Get()   => the report, nil   // build runs here
//	l.Get()   => the same pointer, nil   // build does not run
func (l *Lazy) Get() (*Report, error) {
	// TODO(candidate): build once, then reuse.
	panic("not implemented")
}

// Built reports whether the subject currently exists. It is false before the
// first Get, false after a failed build, and true after a successful one.
//
// Example:
//
//	l.Built()   => false
//	l.Get(); l.Built()   => true
func (l *Lazy) Built() bool {
	// TODO(candidate): report whether the subject is present.
	panic("not implemented")
}

// Rows returns the row count of the subject, building it if needed. It reports
// the build error unchanged when the subject cannot be built.
//
// Examples:
//
//	l.Rows()   => 12, nil
//	failing.Rows()   => 0, err
func (l *Lazy) Rows() (int, error) {
	// TODO(candidate): delegate through the same lazy path.
	panic("not implemented")
}

// Reset drops the built subject, so the next Get builds a fresh one. Resetting a
// proxy that has not built anything does nothing.
//
// Example:
//
//	l.Get(); l.Reset(); l.Built()   => false
func (l *Lazy) Reset() {
	// TODO(candidate): forget the subject.
	panic("not implemented")
}
