# Lazy (Virtual) Proxy

## Intuition

A virtual proxy separates *deciding what the subject is* from *paying for it*. The
constructor captures a recipe — a function value — and the cost is deferred to the
first caller who actually needs the result. If nobody needs it, nobody pays.

The subtlety is the failure path. A build that fails has produced nothing, so
there is nothing to memoize; if the proxy stored the error instead, one transient
outage during start-up would poison the process for its whole lifetime. Cache the
success, retry the failure.

## Approach

1. Fields: `build func() (*Report, error)` and `subject *Report`.
2. `Get`: if `subject != nil`, return it. Otherwise call `build`.
3. On error, return `nil, err` and leave `subject` nil.
4. On success, store the pointer and return it.
5. `Built` is `l.subject != nil`; `Reset` is `l.subject = nil`.
6. `Rows` calls `Get` and returns `0, err` or `r.Rows, nil`.

## Solution

```go
type Lazy struct {
	build   func() (*Report, error)
	subject *Report
}

func NewLazy(build func() (*Report, error)) *Lazy {
	return &Lazy{build: build}
}

func (l *Lazy) Get() (*Report, error) {
	if l.subject != nil {
		return l.subject, nil
	}
	r, err := l.build()
	if err != nil {
		return nil, err
	}
	l.subject = r
	return r, nil
}

func (l *Lazy) Built() bool { return l.subject != nil }

func (l *Lazy) Rows() (int, error) {
	r, err := l.Get()
	if err != nil {
		return 0, err
	}
	return r.Rows, nil
}

func (l *Lazy) Reset() { l.subject = nil }
```

## Walkthrough

`NewLazy(build)` only copies the function value into the struct — `built` stays 0,
which is what `TestConstructorDoesNotBuild` asserts. The first `Get` sees a nil
`subject`, runs `build`, stores the returned pointer, and hands it back. Four more
`Get` calls take the early return and compare equal by pointer, so `built` stays 1.

In `TestFailedBuildIsNotRemembered`, `build` returns `nil, errBuild`; the error
branch returns before the assignment, so `subject` is still nil and `Built()` is
false. Flipping `fail` to false makes the third call succeed, and the fourth is
served from the field — `built` ends at 3, not 4.

`TestWarmGetDoesNotAllocate` measures the early-return path: a pointer read and a
`nil` error, which the compiler turns into two register moves. Nothing escapes,
so `AllocsPerRun` reports 0. Building a fresh `Report` on each call — or returning
`*Report` by value into an interface — would allocate every time.

## Pitfalls

- Calling `build()` inside `NewLazy` "to fail fast": that is exactly the eager
  construction the pattern exists to avoid.
- Keeping a separate `built bool` next to `subject` and letting the two drift —
  `Reset` clears one and not the other.
- Storing the error (`l.err = err`) and short-circuiting later calls, so a
  transient failure is permanent.
- Setting `l.subject = r` *before* checking `err`, which caches a nil subject and
  makes `Built()` lie.
- Returning `*l.subject` (a copy) instead of the pointer: callers stop sharing one
  subject and the pointer-identity test fails.
- Assuming `Get` is safe from several goroutines — it is not; two racing callers
  can both see nil and build twice. Making that safe is a different puzzle.
- Nilling `build` in `Reset`, which makes the proxy unable to rebuild.
