# Shared Option Slice

## Intuition

`base` has `len 3, cap 8`. `append(base, opts...)` therefore does **not** allocate:
it writes the caller's options into `base[3:]` — the package-level array — and
returns a longer header over that same memory. Every concurrent `New` writes to the
same slots and then reads them back. Whoever writes last wins, and the reader may be
someone else entirely.

Sequentially this is invisible: each call writes then immediately reads, so tests
that call `New` one at a time pass. That is why the bug reached production, and why
the graded test must be concurrent.

Note that `len(base)` never changes — the shared write is into the array beyond the
slice's length. That is enough for a data race and enough to corrupt results.

## Approach

1. Stop merging the lists. Range over `base`, then over `opts`.
2. The result is identical: defaults first, caller's options second, later wins.
3. No shared memory is written at all, so the race disappears rather than being
   synchronised.

## Solution

```go
func New(opts ...Option) Config {
	var c Config
	for _, opt := range base {
		opt(&c)
	}
	for _, opt := range opts {
		opt(&c)
	}
	return c
}
```

## Walkthrough

With the bug, goroutine A running `New(WithPort(9000))` writes its option into
`base[3]`, and goroutine B running `New(WithPort(9015))` overwrites `base[3]` before
A's loop reaches it. A then applies B's option and reports port 9015 — the exact
failure the test prints. The race detector flags the same two writes.

With the fix, each goroutine only reads `base` (never written after init) and ranges
over its own variadic slice, which lives in its own frame.

## Pitfalls

- `base[:len(base):len(base)]` — correct, and it forces `append` to copy, so it
  restores the per-call allocation the spare capacity was meant to remove.
- Guarding the append with a mutex: it removes the detector warning but still lets
  one call's options sit in shared memory, and serialises a hot path.
- `slices.Concat(base, opts)` — correct but allocates every call.
- Copying `base` into a local at `init` time and appending to *that* — same bug,
  new variable.
- Concluding the code is fine because every sequential test passes.
