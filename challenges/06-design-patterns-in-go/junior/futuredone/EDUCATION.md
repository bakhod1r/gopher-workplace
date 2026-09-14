# Non-Blocking Future Reads

## Intuition

The completion channel already carries the whole answer: open means "not settled",
closed means "settled". A blocking `Get` receives from it. A poll asks the same
channel whether a receive *would* succeed, and `select` with a `default` arm is how
Go asks that question without committing to the wait.

## Approach

1. Build the future exactly as the blocking one: channel plus `sync.Once`.
2. Write `TryGet` as a `select` over `<-f.done` with a `default` branch.
3. Define `IsDone` in terms of that peek, so the two can never disagree.

## Solution

```go
func New[T any]() *Future[T] {
	return &Future[T]{done: make(chan struct{})}
}

func (f *Future[T]) Resolve(v T) {
	f.once.Do(func() {
		f.val = v
		close(f.done)
	})
}

func (f *Future[T]) Get() T {
	<-f.done
	return f.val
}

func (f *Future[T]) IsDone() bool {
	_, ok := f.TryGet()
	return ok
}

func (f *Future[T]) TryGet() (T, bool) {
	select {
	case <-f.done:
		return f.val, true
	default:
		var zero T
		return zero, false
	}
}
```

## Walkthrough

On a fresh future `f.done` is open, so the receive case in `TryGet` is not ready and
`select` takes `default`: the call returns `(zero, false)` immediately. `IsDone`
forwards that `false`.

Once `Resolve("ok")` has run `f.once.Do`, the value is written and the channel is
closed. A receive on a closed channel is always ready, so the first case is chosen
every time and `TryGet` returns `("ok", true)`. Nothing is consumed — closing is a
permanent broadcast, not a queued item, so a thousand pollers all see it.

The ordering inside `Resolve` is what makes the unlocked read of `f.val` sound: the
write precedes the close, and the close precedes every successful receive.

## Pitfalls

- Peeking with `if len(f.done) > 0` — a `chan struct{}` never holds a buffered
  element, so this is always false.
- Tracking a separate `done bool` field updated outside `once`: it can be read as
  false after the channel is closed, so `IsDone` and `Get` disagree.
- Writing `case <-f.done:` with no `default:` — that is the blocking `Get` again, and
  the status endpoint hangs.
- Returning `f.val` from the `default` arm: an unsettled future then leaks whatever
  the field happens to hold instead of the zero value.
- Using `time.After(0)` as a "non-blocking" arm — it allocates a timer and can still
  lose the race against the ready channel.
- Reading `f.val` without going through the channel at all; there is then no
  happens-before edge and the value can be observed half-written.
