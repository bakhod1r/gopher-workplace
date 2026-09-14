# Waiting for many futures

## Intuition

`Wait` looks like it needs concurrency machinery and needs none. The futures are
already running; `Get` blocks until one of them is done. Looping over them in
order and calling `Get` costs the same wall-clock time as any fancier scheme —
the total is the slowest future either way — and it produces the results already
in argument order, with no shared state to guard.

`WaitAny` is the opposite shape: it must not block on the slowest, so it does need
a fan-in. One goroutine per future receives that future's result and pushes it onto
a channel; the first value to arrive wins. The channel must be buffered to
`len(futures)`, otherwise every loser blocks on a send nobody will ever receive —
a goroutine leak dressed up as a working function.

## Approach

1. `Wait`: allocate `vals := make([]int, len(futures))`, and a `firstErr error`.
   Loop with `for i, f := range futures`, call `Get`, store the value, and record
   the error only if `firstErr == nil`. Because the loop runs in index order, that
   condition *is* "first by position". Return `nil, firstErr` on failure.
2. `WaitAny`: return `-1, 0, nil` for the empty case. Otherwise make a buffered
   `chan result` of `len(futures)`, launch a goroutine per future that calls `Get`
   and sends `{i, val, err}`, then receive one value and return it.
3. `Collect`: `Start` each fn into a slice, then `return Wait(futures...)`.

## Solution

```go
func Wait(futures ...*Future) ([]int, error) {
	vals := make([]int, len(futures))
	var firstErr error
	for i, f := range futures {
		v, err := f.Get()
		vals[i] = v
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		return nil, firstErr
	}
	return vals, nil
}

func WaitAny(futures ...*Future) (int, int, error) {
	if len(futures) == 0 {
		return -1, 0, nil
	}
	type result struct {
		idx int
		val int
		err error
	}
	ch := make(chan result, len(futures))
	for i, f := range futures {
		go func() {
			v, err := f.Get()
			ch <- result{i, v, err}
		}()
	}
	r := <-ch
	return r.idx, r.val, r.err
}

func Collect(fns ...func() (int, error)) ([]int, error) {
	futures := make([]*Future, len(fns))
	for i, fn := range fns {
		futures[i] = Start(fn)
	}
	return Wait(futures...)
}
```

## Walkthrough

`Wait(ok(1), slowFail(errA), fastFail(errB))`: `errB` happens first in time, but
the loop reaches index 1 before index 2, so `firstErr` is already `errA` when
`errB` arrives and the `firstErr == nil` guard drops it. Swap the sleeps around and
the answer is unchanged — that is the point.

`TestWaitWaitsForEveryFuture` fails the moment the loop `return`s early on error:
the two sleeping futures have not incremented the counter yet, so `finished` is 1.

`Collect` must start every fn *before* waiting for any of them. Starting and
waiting inside one loop (`Wait(Start(fn))` per iteration) runs them serially, and
the test's fns block until both have started, so a serial version deadlocks rather
than merely being slow.

## Pitfalls

- Returning as soon as a failure is seen: fast, wrong, and it leaks the futures
  still running.
- Taking the first error to *arrive* (a `select` over a shared error channel), so
  the reported error changes run to run.
- Overwriting `firstErr` on every failing future — that reports the *last* error.
- Returning the partially filled `vals` alongside the error; the contract says
  `nil`.
- An unbuffered channel in `WaitAny`: the winner is received, every loser blocks
  on its send forever.
- `Collect` calling `fn()` inline instead of `Start(fn)`, so nothing overlaps.
- Assuming `Get` can only be called once and caching results in a map "to avoid a
  second call" — `Get` on a resolved future is just two field reads.
