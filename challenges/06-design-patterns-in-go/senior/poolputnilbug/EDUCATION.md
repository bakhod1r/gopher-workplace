# Everything Comes Back

## The bug

`Put` trusts its argument:

```go
func (p *Pool) Put(b *Buffer) {
	b.Reset()
	p.mu.Lock()
	defer p.mu.Unlock()
	p.free = append(p.free, b)
}
```

There is no check that `b` is non-nil, and none that it belongs to this pool. A
nil argument panics immediately inside `Reset`; a foreign buffer is parked and
handed to the next borrower of the wrong pool — while the pool that built it
still counts it as out on loan.

## Why it looks correct

It is the textbook `Put`: reset, lock, append. The reset is complete, the locking
is right, the LIFO free list is right. Everything the function *does* is correct;
the omission is what it does not ask.

And the calling convention hides the problem. `p.Put(b)` right after `b := p.Get()`
is always valid, which is how it is written in every example and every test the
author wrote. The invalid calls appear later, in `defer`s attached to error paths
and in code that was merged from somewhere else — far from the pool, and only
under conditions nobody reproduces locally.

The ownership machinery is even already there: `Buffer.owner` is set in `Get`,
`Owns` is written and handles nil. Nothing calls it.

## The fix

Refuse anything that is not a live buffer of this pool, and count it:

```go
func (p *Pool) Put(b *Buffer) {
	if !p.Owns(b) {
		p.mu.Lock()
		p.rejected++
		p.mu.Unlock()
		return
	}
	b.Reset()

	p.mu.Lock()
	defer p.mu.Unlock()
	p.free = append(p.free, b)
}
```

`Owns` returns false for nil, so one check covers both cases. The refusal is
silent to the caller and visible in `Rejected`, which is the split that suits a
cleanup path: the request must not fail because its `defer` was over-eager, but
the pattern must not be invisible either.

## Walkthrough

`TestDeferredPutOnAnErrorPath` is the shape that produces the nil in practice:

```go
var b *Buffer
defer p.Put(b)      // deferred before b is assigned
```

With the bug, `b.Reset()` dereferences nil and the panic surfaces inside the pool
package — where nobody will think to look, because the pool "has been stable for
a year".

`TestForeignBufferDoesNotReachTheNextBorrower` is the quieter half. `other.Get()`
handed a buffer out; `mine.Put()` parks it; a borrower of `mine` now holds an
object `other` believes is still lent. Both pools' `Created`/`Idle` accounting is
now fiction, and two goroutines can end up writing the same array with no data
race the detector can see — because, as far as the runtime is concerned, they
were handed the same pointer legitimately.

`TestPutKeepsOwnership` guards the over-correction: `Reset` must preserve
`b.owner`, or the pool starts rejecting its own buffers after one cycle and
`Created` climbs forever.

## Pitfalls

- Checking `b != nil` only, and leaving foreign buffers accepted — half the bug,
  and the half that is harder to debug.
- Panicking on a foreign buffer (`panic("not my buffer")`): technically it finds
  the caller faster, but it converts a cleanup-path mistake into a crashed
  request.
- Returning early *before* incrementing `rejected`, so the metric never fires and
  nobody learns the calls are happening.
- Incrementing `rejected` without the lock — a data race on a field every other
  method reads under `p.mu`.
- Calling `b.Reset()` before the ownership check: a foreign buffer is then wiped
  even though it is refused, destroying data its real owner still holds.
- Making `Reset` a value receiver or dropping `owner` from it, which breaks
  ownership on the way back in.
