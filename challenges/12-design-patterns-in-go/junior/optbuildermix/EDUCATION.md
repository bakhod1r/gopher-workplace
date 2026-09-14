# Builder and Options Together

## Intuition

Both patterns answer "how do I configure this?", and they answer it for different
callers. The builder's setters are for the fields you know at the call site and
want the compiler to check. Options are for configuration that travels: a slice of
them can be built somewhere else entirely and handed over.

Putting them in one type costs almost nothing — the builder keeps a `[]Option`
alongside its fields — and the only real decision is the order in `Build`. Options
last means the open-ended layer can override the fixed one, which is what you want
when the options came from the caller who is furthest from the defaults.

## Approach

1. Each `With*` returns a closure over its argument: `func(s *Server) { s.Port = port }`.
   `WithTag` appends rather than assigns.
2. `NewBuilder` returns `&Builder{host: host, port: DefaultPort, maxConns: DefaultMaxConns}`.
3. `Port`, `MaxConns`, `With` assign or append, then `return b`.
4. `Build` constructs the `Server` from the builder's fields, then ranges
   `b.opts`, skipping nils and calling the rest on it.

## Solution

```go
func WithPort(port int) Option {
	return func(s *Server) { s.Port = port }
}

func WithTLS() Option {
	return func(s *Server) { s.TLS = true }
}

func WithTag(tag string) Option {
	return func(s *Server) { s.Tags = append(s.Tags, tag) }
}

func NewBuilder(host string) *Builder {
	return &Builder{host: host, port: DefaultPort, maxConns: DefaultMaxConns}
}

func (b *Builder) Port(port int) *Builder {
	b.port = port
	return b
}

func (b *Builder) MaxConns(n int) *Builder {
	b.maxConns = n
	return b
}

func (b *Builder) With(opts ...Option) *Builder {
	b.opts = append(b.opts, opts...)
	return b
}

func (b *Builder) Build() *Server {
	s := &Server{
		Host:     b.host,
		Port:     b.port,
		MaxConns: b.maxConns,
	}
	for _, opt := range b.opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}
```

## Walkthrough

`NewBuilder("db").Port(5432).With(WithPort(443)).Build()` builds a `Server` whose
port is 5432 — the setter's value — and then runs one option that overwrites it
with 443. Swap the two phases in `Build` and the answer becomes 5432; both are
implementable, only one matches the documented contract.

`TestOptionsAreValues` is the reason options exist at all. `secure := []Option{WithTLS(), WithPort(443)}`
is a configuration *value*: it can be returned from a function, stored in a
package variable, or read from a table, and handed to any builder.

`TestBuildTwiceGivesSeparateServers` pins that `Build` reads rather than consumes.
Each call allocates a new `Server`, so mutating the first cannot be seen by the
second — and the options, being functions, run again against the new value.

## Pitfalls

- Value receivers on the setters (`func (b Builder) Port(...) Builder`): every
  call mutates a copy, and the chain silently loses everything.
- Applying the options *before* the builder's fields, so a setter overrides an
  option — the opposite of the contract.
- Applying the options inside `With` instead of `Build`: there is no `Server` yet,
  and the builder stops being reusable.
- `s.Tags = append(s.Tags, tag)` inside `WithPort`-style set semantics — tags
  accumulate on purpose, ports do not.
- Caching the built `Server` in the builder and returning it from every `Build`:
  two callers then share one object.
- Calling a nil option, which panics inside `Build` for a mistake made in the
  caller's config list.
- Returning `*Server` from `Build` but storing a `Server` in the builder — the
  copy is where the aliasing bugs start.
