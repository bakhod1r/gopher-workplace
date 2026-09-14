# A future that can fail

## Intuition

The whole type rests on one channel used as a one-shot broadcast. A send wakes one
waiter; a *close* wakes all of them, forever. So `done` is never sent on — it is
closed exactly once, at the moment the result becomes readable.

That also settles the memory model question. `close(done)` happens-before any
receive that observes it, so a goroutine that has returned from `<-f.done` is
guaranteed to see the `val` and `err` written just before the close. No mutex is
needed on the read path at all.

`sync.Once` supplies the "exactly once" and, with a captured flag, tells the caller
whether *this* call was the one that ran.

## Approach

1. `Resolve`: run the assignment plus `close(f.done)` inside `f.once.Do`, setting a
   local `won = true` in the same closure; return `won`.
2. `Get`: `<-f.done`, then return `f.val, f.err`.
3. `Done`: `select` on `<-f.done` with a `default` — true only in the first case.
4. `TryGet`: same `select`; the ready branch returns the pair, `default` returns
   `zero, ErrNotReady`.
5. `Go`: `p, f := New[T]()`, launch `go func(){ p.Resolve(fn()) }()`, return `f`.
   `fn()`'s two results feed `Resolve`'s two parameters directly.

## Solution

```go
func (p *Promise[T]) Resolve(val T, err error) bool {
	won := false
	p.f.once.Do(func() {
		p.f.val, p.f.err = val, err
		won = true
		close(p.f.done)
	})
	return won
}

func (f *Future[T]) Get() (T, error) {
	<-f.done
	return f.val, f.err
}

func (f *Future[T]) TryGet() (T, error) {
	select {
	case <-f.done:
		return f.val, f.err
	default:
		var zero T
		return zero, ErrNotReady
	}
}

func (f *Future[T]) Done() bool {
	select {
	case <-f.done:
		return true
	default:
		return false
	}
}

func Go[T any](fn func() (T, error)) *Future[T] {
	p, f := New[T]()
	go func() { p.Resolve(fn()) }()
	return f
}
```

## Walkthrough

Four goroutines racing in `Resolve` all enter `once.Do`; one runs the closure and
the other three block until it returns, then skip it. Only the running one sets its
own `won`, so exactly one `true` comes back — and because the closure closed `done`,
the other three return to a future that is already readable.

`TestGetBlocksUntilResolved` works because the receive in `Get` cannot proceed on an
open channel: the goroutine parks until `close(done)`, then reads the fields the
resolver wrote *before* the close.

`Go(fn)` returning before `fn` finishes is what `TestGoRunsConcurrently` checks:
`Done()` must be false while `fn` is parked on `release`. Calling `fn()` inline and
then resolving would pass every other test and fail that one.

## Pitfalls

- Sending on `done` instead of closing it: the second waiter blocks forever.
- Reading `f.val` before receiving from `done` — a data race, and `-race` says so.
- Guarding with a plain `resolved bool` checked then set: two goroutines both see
  false, both close, and the second `close` panics.
- Returning `true` unconditionally from `Resolve`, or returning `!alreadyDone`
  computed outside the `Once` — same race, quieter symptom.
- `TryGet` returning `ErrNotReady` for a future that resolved *with* an error;
  once resolved it must report the real error.
- `Go` calling `fn()` before starting the goroutine, so nothing is asynchronous.
- Adding a mutex around `Get` "for safety": correct but pointless, and it serialises
  every reader on a value that never changes again.
