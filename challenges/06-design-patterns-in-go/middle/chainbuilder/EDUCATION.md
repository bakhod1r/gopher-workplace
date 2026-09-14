# Building the Chain

## Intuition

A slice of handlers and a linked chain hold the same order, but they answer different
questions. From a slice you can ask "who is at index 3"; from a chain you can hand
somebody a `*Link` and they hold *the rest of the chain* — nothing before it is even
reachable. That property is what the pattern trades the slice for.

Building it is a single pass. The neat trick is that a nil `*Link` is a perfectly good
value: Go dispatches methods on a nil pointer receiver fine, so `(*Link)(nil)` can mean
"the empty chain" and every method just has to handle `l == nil` as its base case.
Do that and the walk never needs an `if l.next != nil` anywhere.

## Approach

1. Walk `handlers` backwards, skipping nils, prepending each one:
   `head = &Link{handler: h, next: head}`. Starting from `head = nil` makes the last
   link's `next` nil for free.
2. `Len` and `Next` start with `if l == nil { return 0 / nil }`.
3. `Handle` starts with the same nil check, tries `l.handler`, and returns the claim if
   there is one; otherwise it delegates to `l.next.Handle(req)` — which terminates on
   the nil receiver.

## Solution

```go
func Build(handlers []Handler) *Link {
	var head *Link
	for i := len(handlers) - 1; i >= 0; i-- {
		if handlers[i] == nil {
			continue
		}
		head = &Link{handler: handlers[i], next: head}
	}
	return head
}

func (l *Link) Len() int {
	n := 0
	for ; l != nil; l = l.next {
		n++
	}
	return n
}

func (l *Link) Next() *Link {
	if l == nil {
		return nil
	}
	return l.next
}

func (l *Link) Handle(req Request) (string, bool) {
	if l == nil {
		return "", false
	}
	if reply, ok := l.handler.Handle(req); ok {
		return reply, true
	}
	return l.next.Handle(req)
}
```

## Walkthrough

`Build([cash, card, wire])` starts with `head = nil`, prepends `wire` (whose `next` is
therefore nil — the end of the chain), then `card`, then `cash`, and returns the `cash`
link. Order is preserved even though the loop runs backwards, because prepending
reverses a reversal.

`TestBuildLinksInOrder` then calls `c.Next().Handle(Request{Kind: "cash"})` and requires
`false`: from the second link the cash handler is unreachable, which is the whole point
of the linked form. `TestHandleStopsAtTheFirstClaim` records the trace and requires
`[a b]` — `c` is never asked, so a handler with side effects behind the winner stays
quiet.

`TestChainIsIndependentOfTheSlice` rewrites `hs[1]` after the build. Since `Build`
copied each handler *value* into its own `Link`, the chain still answers `"charged"`.

## Pitfalls

- Building forwards without a tail pointer, which reverses the priority order.
- Building forwards *with* a tail pointer but forgetting the empty-slice case, so the
  head is a zero `Link` with a nil handler that panics on the first request.
- Omitting the nil-receiver checks: `Len`/`Handle` then panic at the end of the chain
  instead of terminating.
- Linking nil handlers, so `Len` overcounts and the walk panics when it reaches one.
- Storing the slice in the head link and indexing it at handle time — that is the slice
  design again, and it re-aliases the caller's data.
- Continuing the walk after a claim and returning the *last* answer instead of the
  first.
