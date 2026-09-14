// Package decoratedoublewrapbug — Gopher Workplace challenge.
package decoratedoublewrapbug

// Handler turns a request into a response.
type Handler func(req string) string

// Middleware decorates a Handler.
type Middleware func(next Handler) Handler

// Counter counts how many times its middleware layer was entered.
type Counter struct{ N int }

// Count returns a middleware incrementing the counter on every request.
func Count(c *Counter) Middleware {
	return func(next Handler) Handler {
		return func(req string) string {
			c.N++
			return next(req)
		}
	}
}

// Tag wraps the response in <name>…</name>.
func Tag(name string) Middleware {
	return func(next Handler) Handler {
		return func(req string) string {
			return "<" + name + ">" + next(req) + "</" + name + ">"
		}
	}
}

// Router registers middleware once and builds handlers from it.
type Router struct {
	mw      []Middleware
	wrapped Handler
	base    Handler
}

// NewRouter returns a router over the base handler.
func NewRouter(base Handler) *Router {
	return &Router{base: base}
}

// Use appends a middleware. Middlewares apply outermost-first in the order added.
func (r *Router) Use(mw Middleware) *Router {
	r.mw = append(r.mw, mw)
	r.wrapped = nil // the composed handler is stale now
	return r
}

// build composes base with every registered middleware, outermost first.
func (r *Router) build() Handler {
	h := r.base
	for i := len(r.mw) - 1; i >= 0; i-- {
		h = r.mw[i](h)
	}
	return h
}

// Handler returns the composed handler.
//
// The composition is cached: every call returns a handler with each registered
// middleware applied exactly once, however many times Handler is called.
//
// Examples:
//
//	r := NewRouter(Echo).Use(Tag("a"))
//	r.Handler()("x") => "<a>x</a>"
//	r.Handler()("x") => "<a>x</a>"
func (r *Router) Handler() Handler {
	// CHANGE CODE BELOW THIS LINE
	if r.wrapped == nil {
		r.wrapped = r.build()
	}
	h := r.wrapped
	for i := len(r.mw) - 1; i >= 0; i-- {
		h = r.mw[i](h)
	}
	return h
	// CHANGE CODE ABOVE THIS LINE
}

// Echo returns the request unchanged.
func Echo(req string) string { return req }
