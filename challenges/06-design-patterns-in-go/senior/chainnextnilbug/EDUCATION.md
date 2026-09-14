# The End of the Chain

## Intuition

`Build` is a fold. It walks the handler list backwards and wraps each handler in a
link whose `next` is everything built so far:

```
link(h0, link(h1, link(h2, seed)))
```

Every fold needs a seed, and the seed is not an implementation detail — it *is* the
answer for the empty chain, and it is what the last link falls through to when nobody
claims the request. Seeding with `var next Handler` seeds with nil, and nil is not a
`Handler`: it is the absence of one. The chain is then correct for every request that
some handler claims, and fatal for every request that none does.

The package already ships the right seed. `Unhandled` is a null object — a real
handler that claims nothing — and it exists precisely so that `link.Handle` can call
`l.next.Handle(req)` unconditionally, with no nil test on the hot path.

## Approach

1. Notice that `link.Handle` dereferences `l.next` with no guard, so `next` must never
   be nil.
2. Notice that `Build`'s return value is the same variable, so the seed also decides
   what `Build()` with no handlers hands back.
3. Seed the fold with `Unhandled` instead of the nil interface value.

## Solution

```go
func Build(handlers ...Handler) Handler {
	next := Unhandled

	for i := len(handlers) - 1; i >= 0; i-- {
		if handlers[i] == nil {
			continue
		}
		next = &link{h: handlers[i], next: next}
	}
	return next
}
```

## Walkthrough

`TestUnclaimedRequestReportsFalse` sends an amount over every ceiling. Each link
declines and delegates; the last link calls `l.next.Handle`, `l.next` is the nil
interface value, and the process panics. With `Unhandled` as the seed the same walk
ends in a handler that returns `(Response{}, false)` — which is exactly the "nobody
claimed it" answer the caller was promised.

`TestEmptyChainClaimsNothing` and `TestChainOfNilHandlersOnly` never enter the loop
body at all (the second one `continue`s past every element), so `Build` returns the
seed unchanged. With the bug that is a nil `Handler`, and the caller cannot even make
the call. This is why the seed matters twice: it terminates the chain *and* it is the
empty chain.

The tests wrap every call in `call`, which recovers and reports the symptom, because a
raw panic in a chain-of-responsibility walk gives a stack trace deep inside `link` and
says nothing about the real defect: the terminator.

## Pitfalls

- Seeding with `nil` and "fixing" it by adding `if l.next == nil { return Response{},
  false }` to `link.Handle` — that works, but it puts a branch on every hop and still
  leaves `Build()` returning a nil `Handler` to the caller.
- Returning `Unhandled` only in the `len(handlers) == 0` case: the fall-off-the-end
  panic on a non-empty chain survives.
- Seeding with `&link{}` — a link with a nil `h`, which panics one hop earlier.
- Building left-to-right instead of right-to-left, which inverts the priority order
  while appearing to fix the nil.
- Dropping the `handlers[i] == nil` check while restructuring, so a sparse chain builds
  a link around a nil handler.
- Declaring `var next Handler = Unhandled` inside the loop rather than before it, which
  re-seeds on every iteration and produces a chain one handler long.
