# The Future That Never Arrives

## The bug

`waitChanLocked` hands back whatever is in the field:

```go
func (f *Future) waitChanLocked() chan struct{} {
	return f.done
}
```

For a `Future` from `New()` that is a real channel. For a zero-value `Future` it
is nil — and nil channels have two behaviours that look nothing like each other:

- `<-nil` blocks **forever**, so `Get` never returns;
- `close(nil)` **panics**, so `Resolve` crashes the process.

One missing line, two incident reports that nobody connects.

## Why it looks correct

The function is a one-line accessor whose entire job is to centralise the channel
— and it does centralise it. `New()` initialises the field, every test that uses
`New()` passes, and the type's own methods are all correctly locked.

What breaks it is a rule the code never states: `Future` *must* be built by
`New()`. Go programmers do not expect that. `sync.Mutex`, `bytes.Buffer`,
`sync.WaitGroup` and `sync.Once` all work from their zero value, so embedding a
`Future` in a struct literal is the natural thing to do — and it is the one thing
this type cannot survive.

## The fix

Create the channel on first use:

```go
func (f *Future) waitChanLocked() chan struct{} {
	if f.done == nil {
		f.done = make(chan struct{})
	}
	return f.done
}
```

The caller already holds `f.mu`, so the lazy init is race-free, and every path
goes through this one function — `Get` to wait on it, `Wait` to hand it out,
`Resolve` to close it. That is what makes "the same channel" true for all of
them.

An already-resolved zero-value future is worth checking: `Resolve` closes the
channel it just created, so a later `Get` receives from a closed channel and
returns immediately, exactly as for a `New()` future.

## Walkthrough

`TestZeroValueInsideAStruct` is the production shape. `j := &job{ID: "j-1"}` gives
`j.Result` a nil `done`. The worker calls `Resolve`, which reaches
`close(f.waitChanLocked())` with nil — panic on the worker goroutine, taking the
process with it. Comment the panic out and the other half appears: the handler in
`Get` receives from nil and parks forever, holding its request, its connection and
whatever else the goroutine references.

`TestWaitIsTheSameChannelAcrossCalls` guards the tempting non-fix: making `Wait`
return a *fresh* channel when `done` is nil. That silences the nil-channel panic
in `Wait` and leaves every waiter parked on a channel `Resolve` will never see.

`TestZeroValueGetBlocksUntilResolved` pins the other direction — the lazy init
must not make an unresolved future look resolved. The channel is created open;
only `Resolve` closes it.

Note how the tests call `Get`: never directly, always in a goroutine raced against
`time.After`. A test that calls a hanging `Get` inline does not fail, it hangs,
and `go test` reports a 10-minute panic with no useful message.

## Pitfalls

- Initialising in `New()` only, and documenting "always use New" — a comment
  cannot stop a struct literal.
- Lazy-initialising inside `Get` but not `Resolve` (or the reverse): the two then
  use different channels and the waiter never wakes.
- Returning a fresh channel per call from `Wait`, which converts a hang into a
  subtler hang.
- Using `sync.Once` for the channel *and* keeping the mutex: two mechanisms
  guarding one field, and the `Once` still has to be reached from every path.
- Guarding with `if f.done == nil` outside the lock — that is a data race, and
  two goroutines can each create a channel.
- Making `Resolve` skip the close when `done` is nil "because nobody is waiting":
  a waiter can arrive later, and it would wait on a channel that is already
  logically closed.
