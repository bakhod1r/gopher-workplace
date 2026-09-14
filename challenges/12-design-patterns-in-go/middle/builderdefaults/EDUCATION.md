# Unset Is Not Zero

## Intuition

"Default the fields that are still zero" is the same bug as applying defaults after
options: it infers intent from a value that carries none. The fix is to stop
inferring. Record presence explicitly when the setter runs, and `Build` reads that
flag instead of guessing from the value.

Seeding the builder with the defaults at construction is the other tempting shortcut,
and it breaks `var b Builder` — the zero builder would then produce a zero server.
Keeping the defaults in `Build` is what makes the zero value usable.

## Approach

1. Give the builder a value field and a `set` flag per field.
2. Each setter writes both, then returns `b`.
3. `IsSet` maps the name to the matching flag, defaulting to `false`.
4. `Build` picks value-or-default per field from the flag.

## Solution

```go
type Builder struct {
	addr        string
	addrSet     bool
	timeout     time.Duration
	timeoutSet  bool
	maxConns    int
	maxConnsSet bool
	verbose     bool
	verboseSet  bool
}

func NewBuilder() *Builder { return &Builder{} }

func (b *Builder) Addr(addr string) *Builder {
	b.addr, b.addrSet = addr, true
	return b
}

func (b *Builder) Timeout(d time.Duration) *Builder {
	b.timeout, b.timeoutSet = d, true
	return b
}

func (b *Builder) MaxConns(n int) *Builder {
	b.maxConns, b.maxConnsSet = n, true
	return b
}

func (b *Builder) Verbose(v bool) *Builder {
	b.verbose, b.verboseSet = v, true
	return b
}

func (b *Builder) IsSet(field string) bool {
	switch field {
	case "addr":
		return b.addrSet
	case "timeout":
		return b.timeoutSet
	case "maxconns":
		return b.maxConnsSet
	case "verbose":
		return b.verboseSet
	}
	return false
}

func (b *Builder) Build() Server {
	s := Server{Addr: DefaultAddr, Timeout: DefaultTimeout, MaxConns: DefaultMaxConns, Verbose: DefaultVerbose}
	if b.addrSet {
		s.Addr = b.addr
	}
	if b.timeoutSet {
		s.Timeout = b.timeout
	}
	if b.maxConnsSet {
		s.MaxConns = b.maxConns
	}
	if b.verboseSet {
		s.Verbose = b.verbose
	}
	return s
}
```

A pointer-per-field builder (`addr *string`) encodes the same thing with `nil` as
"unset" and costs an allocation per set field; flags are cheaper and keep `Build`
free of dereferences.

## Walkthrough

`NewBuilder().MaxConns(0).Verbose(false)` leaves `maxConnsSet` and `verboseSet` true
with zero values stored. `Build` starts from the four defaults and overwrites only
those two, producing `MaxConns 0` and `Verbose false` while `Addr` and `Timeout`
keep their defaults. A zero-check implementation would restore 256 and `true` here.

## Pitfalls

- `if s.MaxConns == 0 { s.MaxConns = DefaultMaxConns }` — the exact bug this puzzle exists to kill.
- Seeding the builder with defaults in `NewBuilder`, which makes `var b Builder`
  build a zero `Server` and `IsSet` meaningless.
- Setting the flag but forgetting it in one setter, so that field silently ignores the caller.
- Having `IsSet` return `true` for unknown names via a default branch.
- Mutating a package-level `Server` template in `Build` instead of copying it.
