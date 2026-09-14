# Options on the Hot Path

## Intuition

`append(baseline, opts...)` builds a brand-new slice on every call. `baseline` is a
package-level literal with `len == cap`, so the append can never write in place: it
allocates an array sized for the defaults plus the caller's options, copies both in,
and throws it away one loop later. Worse, that array is heap-allocated because it is
derived from package state, which also drags the caller's option closures onto the
heap — hence 3 and 5 allocations instead of 1.

Two lists do not need to become one. Iterating them in sequence produces exactly the
same order with no intermediate slice.

## Approach

1. Apply the defaults first — either by ranging over `baseline`, or by dropping the
   indirection entirely and seeding `c` from a struct literal.
2. Range over `opts` second, so caller options still override defaults.
3. Leave the single unavoidable allocation alone: `&c` escapes into an opaque
   `Option`, and no rewrite of the loop removes that.

## Solution

```go
func New(opts ...Option) Config {
	var c Config
	for _, opt := range baseline {
		opt(&c)
	}
	for _, opt := range opts {
		opt(&c)
	}
	return c
}
```

Or, cheaper still, retiring `baseline` in favour of the literal it encodes:

```go
c := Config{Host: "localhost", Port: 8080, MaxConns: 100}
for _, opt := range opts {
	opt(&c)
}
```

## Walkthrough

`New(WithPort(9000))` with the bug: one array for the merged option list, plus the
`WithPort` closure and `&c` forced to the heap — 3 allocations. With the fix, the
merged array is gone, the closure stays on the caller's stack, and only `&c` escapes:
1 allocation, flat no matter how many options arrive.

`TestDefaultsSurviveEarlierCalls` guards the other half of the hazard. `baseline` here
has no spare capacity, so `append` is forced to copy and the defaults survive by
accident. Give that slice room to grow — say it were built with `make([]Option, 3, 8)` —
and the append would write the caller's options straight into the shared array, so the
next `New()` would silently inherit the previous call's settings.

## Pitfalls

- "Optimising" with `slices.Concat` or `append(append([]Option{}, baseline...), opts...)`,
  which allocates more, not less.
- Caching the merged slice in a package-level variable, trading allocations for a data race.
- Chasing the last allocation by making `New` return `*Config` — that guarantees the
  escape rather than removing it.
- Reordering the loops, so defaults overwrite the caller's options.
- Benchmarking without `b.ReportAllocs()` and concluding the change did nothing.
