# Future Value

## Intuition

A future is one write and many reads, separated in time. The only mechanism Go
needs for that is a channel used as a one-shot flag: it starts open, so receiving
blocks; closing it releases every waiter at once and keeps releasing them forever.

The value itself is an ordinary field. It is safe to read without a lock *because*
of the channel: the write happens before the close, and the close happens before
every receive returns.

## Approach

1. `New` allocates the struct and the channel.
2. `Resolve` runs its body inside `f.once.Do`, so exactly one call ever writes the
   value and closes the channel.
3. `Get` receives from the channel (blocking until it is closed), then reads the field.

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
```

## Walkthrough

`f := New[string]()` gives an open channel, so a `Get` on any goroutine parks on
`<-f.done`. When the producer calls `Resolve("late")`, `once.Do` runs the body:
`f.val = "late"` lands first, then `close(f.done)` wakes every parked receiver.
Each of them proceeds to `return f.val` and sees `"late"` — the ordering is
guaranteed, not lucky.

A second `Resolve(9)` finds the `once` already fired, does nothing, and in
particular never reaches `close`, which on an already-closed channel would panic.
A `Get` issued after all this receives from a closed channel, which returns
immediately, so a settled future costs nothing to read.

## Pitfalls

- Signalling with `f.done <- struct{}{}` instead of `close`: one send wakes exactly
  one waiter, and the second `Get` hangs.
- Calling `close(f.done)` unconditionally in `Resolve` — the second call panics with
  "close of closed channel".
- Writing the value *after* closing the channel: a woken reader can observe the zero
  value.
- Forgetting `make(chan struct{})` in `New`: the zero `Future` has a nil channel, and
  a receive on nil blocks forever.
- Guarding with a plain `if f.settled` boolean and no synchronisation — two
  concurrent `Resolve` calls can both pass the check and both close.
- Returning `Future[T]` by value from `New`: copying a future copies the `sync.Once`
  and the caller's copy settles independently (`go vet` flags the copy).
