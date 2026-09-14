# Server Options

## Intuition

The constructor keeps one source of truth for defaults. Every option is a small
mutation queued up by the caller and replayed by `New` in order. That ordering is
the whole contract: options are not merged or deduplicated, they are applied.

## Approach

1. Each `With…` returns a closure capturing its argument.
2. `New` allocates a `Server` seeded with the defaults.
3. Loop over `opts`, calling each with the pointer.
4. Return the pointer.

## Solution

```go
func WithHost(host string) Option { return func(s *Server) { s.Host = host } }
func WithPort(port int) Option    { return func(s *Server) { s.Port = port } }
func WithMaxConns(n int) Option   { return func(s *Server) { s.MaxConns = n } }
func WithTLS() Option             { return func(s *Server) { s.TLS = true } }

func New(opts ...Option) *Server {
	s := &Server{Host: "localhost", Port: 8080, MaxConns: 100}
	for _, opt := range opts {
		opt(s)
	}
	return s
}
```

## Walkthrough

`New(WithPort(1), WithPort(2))` builds `{localhost 8080 100 false}`, runs the
first closure (`Port = 1`), then the second (`Port = 2`). Nothing compares the
two options — the second simply overwrites, which is why order defines the result.

## Pitfalls

- Declaring the defaults in a package-level `var` and returning `&defaults` — every
  caller then shares one `Server`.
- Applying options before the defaults, so the defaults overwrite the caller.
- Writing `WithPort` as `func WithPort(s *Server, port int)`, which is not an
  `Option` and forces the caller to already hold the server.
- Capturing a loop variable or a pointer to the argument instead of its value.
