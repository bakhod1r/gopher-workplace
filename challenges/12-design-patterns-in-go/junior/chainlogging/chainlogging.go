// Package chainlogging — Gopher Workplace challenge.
package chainlogging

// Handler answers a request.
type Handler interface {
	Handle(req string) string
}

// HandlerFunc adapts a function to Handler.
type HandlerFunc func(req string) string

// Handle implements Handler.
func (f HandlerFunc) Handle(req string) string { return f(req) }

// Log records, in order, what each link in the chain did. The zero Log is ready
// to use.
type Log struct {
	Entries []string
}

// Add appends one entry to the log.
func (l *Log) Add(entry string) { l.Entries = append(l.Entries, entry) }

// Wrap returns a Handler that logs name+" in", delegates to next, logs
// name+" out", and returns whatever next returned.
//
// The wrapper does not change the request or the reply — it only makes the
// traversal observable. Wrap does not log anything itself; only handling does.
//
// Examples:
//
//	var log Log
//	base := HandlerFunc(func(string) string { return "ok" })
//	Wrap("a", &log, base).Handle("req")  => "ok", log.Entries == ["a in", "a out"]
func Wrap(name string, log *Log, next Handler) Handler {
	// TODO(candidate): return a Handler that logs around next.
	panic("not implemented")
}

// Chain wraps base in one logging layer per name, with names[0] outermost, so
// handling runs the names left to right on the way in and right to left on the
// way out. With no names, Chain returns base unchanged.
//
// Chain must not run anything: the log stays empty until Handle is called.
//
// Examples:
//
//	Chain(base, &log)                  => base
//	Chain(base, &log, "a").Handle("r") => "ok", ["a in", "a out"]
//	Chain(base, &log, "a", "b").Handle("r")
//	  => "ok", ["a in", "b in", "b out", "a out"]
func Chain(base Handler, log *Log, names ...string) Handler {
	// TODO(candidate): wrap base so that names[0] ends up outermost.
	panic("not implemented")
}
