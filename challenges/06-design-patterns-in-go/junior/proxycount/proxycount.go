// Package proxycount — Gopher Workplace challenge.
package proxycount

// Service is the subject a proxy stands in front of.
type Service interface {
	Get(key string) string
}

// ServiceFunc adapts a function to Service.
type ServiceFunc func(key string) string

// Get implements Service.
func (f ServiceFunc) Get(key string) string { return f(key) }

// CountingProxy is a pass-through proxy: it forwards every Get to the wrapped
// service unchanged, and records how many times it was called.
type CountingProxy struct {
	// TODO(candidate): add the fields the proxy needs.
}

// NewCountingProxy returns a proxy standing in front of next.
//
// Example:
//
//	p := NewCountingProxy(ServiceFunc(func(k string) string { return "v:" + k }))
//	p.Get("a")   => "v:a"
func NewCountingProxy(next Service) *CountingProxy {
	// TODO(candidate): store next so Get can forward to it.
	panic("not implemented")
}

// Get forwards key to the wrapped service and returns its result unchanged.
// The call is counted whatever the wrapped service returns.
//
// Examples:
//
//	p.Get("a")   => whatever next.Get("a") returned
//	p.Get("")    => whatever next.Get("") returned, and still counted
func (p *CountingProxy) Get(key string) string {
	// TODO(candidate): count the call, then forward it.
	panic("not implemented")
}

// Calls reports how many times Get was called on this proxy, for any key.
//
// Example:
//
//	p.Get("a"); p.Get("b"); p.Get("a")
//	p.Calls()       => 3
func (p *CountingProxy) Calls() int {
	// TODO(candidate): report the total call count.
	panic("not implemented")
}

// CallsFor reports how many times Get was called with this exact key. A key
// that was never requested reports 0.
//
// Examples:
//
//	p.Get("a"); p.Get("b"); p.Get("a")
//	p.CallsFor("a")   => 2
//	p.CallsFor("z")   => 0
func (p *CountingProxy) CallsFor(key string) int {
	// TODO(candidate): report the per-key call count.
	panic("not implemented")
}
