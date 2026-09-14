# Resolved Twice

## The bug

`Resolve` infers "already resolved" from the payload:

```go
if f.val != "" || f.err != nil {
	return false
}
f.val, f.err, f.resolved = val, err, true
close(f.done)
```

A future resolved with `("", nil)` leaves both fields at their zero values, so the
guard reads as "not resolved yet". The next `Resolve` walks straight through it
and closes the already-closed channel: `panic: close of closed channel`.

The struct even carries `resolved` — the flag that knows the truth. `Resolve`
writes it and then asks the value instead.

## Why it looks correct

The guard is short, it is under the mutex, and it passes every test that resolves
to something. The first result is nearly always non-empty — a body, a row, an
error — so the check behaves like a correct one for as long as the data
cooperates.

It is also self-consistent in a way that resists review: the function does set
`resolved`, so a reader scanning it sees a flag being maintained and assumes it is
the flag being read. The bug is not a missing concept, it is the wrong expression
in one `if`.

The trigger, when it comes, is a *value*, not a race: an empty cache body, a
successful delete with no payload, a zero count. `-race` finds nothing, and the
failing requests have nothing in common except their result.

## The fix

Ask the flag:

```go
func (f *Future) Resolve(val string, err error) bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.resolved {
		return false
	}
	f.val, f.err, f.resolved = val, err, true
	close(f.done)
	return true
}
```

The test and the `close` sit in one critical section, so concurrent callers
serialise: the first sets `resolved` before releasing the mutex, and every other
one returns false. `sync.Once` with a captured `won` flag is an equally good
answer; the essential part is that the state, not the payload, decides.

## Walkthrough

`TestSecondResolveAfterAnEmptyResolution` is the incident. `Resolve("", nil)`
settles the future and closes the channel. `Resolve("late", nil)` finds `val == ""`
and `err == nil`, concludes nothing has happened, overwrites the result and closes
the channel again — panic, on whichever goroutine happened to be the loser.

`TestWaitersWakeExactlyOnce` shows the damage beyond the panic. Four goroutines are
parked in `Get`; the first resolution releases them. If a second resolution is
allowed through, it rewrites `val` and `err` *after* readers have been released,
so two waiters on the same future can return different results — a future that is
no longer a value.

`TestRaceResolvesOnce` is the design that makes this routine. `Race` starts three
producers and every one of them calls `Resolve`; two are guaranteed to lose. An
API where losing is normal must make losing cheap and safe.

## Pitfalls

- `if f.done == nil` or a `select`-with-`default` on `f.done` as the guard: the
  `select` version works, but it is a second source of truth that has to stay in
  step with the flag.
- Reading `f.resolved` before taking the lock and closing after — the classic
  check-then-act race; two goroutines both see false.
- `defer close(f.done)` inside `Resolve`, which closes even on the losing path.
- Recovering from the panic (`defer func(){ recover() }()`) instead of preventing
  it: the second resolution still overwrote the result.
- Making the second `Resolve` return an error rather than `false` — every loser in
  a race would then have to handle a non-error.
- Setting `resolved` but leaving readers looking at the payload elsewhere (a
  `Done()` implemented as `f.val != ""`), which reintroduces the same bug in a
  different method.
