// Package decorateorderbug — Gopher Workplace challenge.
package decorateorderbug

// Handler turns a request into a response.
type Handler func(req string) string

// Middleware decorates a Handler.
type Middleware func(next Handler) Handler

// Tag wraps the response in <name>…</name>.
func Tag(name string) Middleware {
	return func(next Handler) Handler {
		return func(req string) string {
			return "<" + name + ">" + next(req) + "</" + name + ">"
		}
	}
}

// Trace records name before calling next and name+":done" after.
func Trace(log *[]string, name string) Middleware {
	return func(next Handler) Handler {
		return func(req string) string {
			*log = append(*log, name)
			resp := next(req)
			*log = append(*log, name+":done")
			return resp
		}
	}
}

// Reject answers with msg without calling next when req equals block.
func Reject(block, msg string) Middleware {
	return func(next Handler) Handler {
		return func(req string) string {
			if req == block {
				return msg
			}
			return next(req)
		}
	}
}

// Echo returns the request unchanged.
func Echo(req string) string { return req }

// Chain composes middlewares into one.
//
// The first middleware is the outermost: Chain(a, b, c)(h) behaves as a(b(c(h))),
// so a sees the request first and shapes the response last.
//
// Examples:
//
//	Chain(Tag("a"), Tag("b"))(Echo)("x") => "<a><b>x</b></a>"
func Chain(mw ...Middleware) Middleware {
	return func(h Handler) Handler {
		// CHANGE CODE BELOW THIS LINE
		for i := range mw {
			if mw[i] == nil {
				continue
			}
			h = mw[i](h)
		}
		// CHANGE CODE ABOVE THIS LINE
		return h
	}
}
