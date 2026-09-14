// Package strategystatebug — Gopher Workplace challenge.
package strategystatebug

// Balancer picks a backend for one request.
type Balancer func(backends []string) string

// CHANGE CODE BELOW THIS LINE

// cursor tracks how far round the rotation we are.
var cursor int

// RoundRobin returns a balancer that walks the backend list in order, starting
// over after the last one.
//
// Each balancer returned by RoundRobin owns its position: two balancers must not
// share a rotation, and one pool's traffic must not advance another's.
func RoundRobin() Balancer {
	return func(backends []string) string {
		if len(backends) == 0 {
			return ""
		}
		pick := backends[cursor%len(backends)]
		cursor++
		return pick
	}
}

// CHANGE CODE ABOVE THIS LINE

// First always picks the first backend.
func First() Balancer {
	return func(backends []string) string {
		if len(backends) == 0 {
			return ""
		}
		return backends[0]
	}
}

// Pool serves requests through a balancer.
type Pool struct {
	backends []string
	pick     Balancer
}

// NewPool returns a pool over a copy of backends.
func NewPool(backends []string, pick Balancer) *Pool {
	return &Pool{
		backends: append([]string(nil), backends...),
		pick:     pick,
	}
}

// Next returns the backend for the next request.
//
// Examples:
//
//	p := NewPool([]string{"a", "b"}, RoundRobin())
//	p.Next() => "a"; p.Next() => "b"; p.Next() => "a"
func (p *Pool) Next() string { return p.pick(p.backends) }
