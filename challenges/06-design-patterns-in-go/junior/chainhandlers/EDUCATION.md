# First Handler Wins

## Intuition

A chain of responsibility is a linear search with side effects. The list is the
policy: earlier handlers have priority, later ones are the fallback. The only thing
the router contributes is *stopping* — the moment a handler says "mine", the walk is
over, and every handler behind it stays untouched.

That is why the answer travels as `(string, bool)`. The string is the payload; the
bool is the claim. A handler that claims with an empty reply has still handled the
request, and the router must not confuse "no answer text" with "no answer".

## Approach

1. Loop over the handlers in index order.
2. Skip a `nil` element — calling `Handle` on a nil interface value panics.
3. Call `Handle`; if the bool is true, return its result immediately.
4. Fall out of the loop with `("", false)`.
5. `First` is the same walk, returning the index instead of the reply.

## Solution

```go
func Chain(handlers []Handler, req Request) (string, bool) {
	for _, h := range handlers {
		if h == nil {
			continue
		}
		if reply, ok := h.Handle(req); ok {
			return reply, true
		}
	}
	return "", false
}

func First(handlers []Handler, req Request) int {
	for i, h := range handlers {
		if h == nil {
			continue
		}
		if _, ok := h.Handle(req); ok {
			return i
		}
	}
	return -1
}
```

## Walkthrough

With the tracing handlers `a` (declines), `b` (claims) and `c` (claims), the loop calls
`a`, gets `false`, continues; calls `b`, gets `true`, and returns on the spot. `c` is
never called — `TestChainStopsAtTheFirstClaim` asserts exactly that by recording the
call trace, because "returns the right string" is not enough: a handler further down
the chain may charge a card or send an email as a side effect.

`TestChainClaimedEmptyReplyStillWins` puts a handler returning `("", true)` in front of
a matching `KindHandler`. The correct walk stops at the first, returning `("", true)`;
an implementation that treats an empty string as "not handled" runs on and answers
`"charged"`.

## Pitfalls

- Recording the result in a variable and returning after the loop — the last claiming
  handler wins instead of the first, and every handler runs.
- Using `reply != ""` as the claim test instead of the bool.
- Forgetting the `nil` check and panicking on a chain with a gap in it.
- Returning `(reply, ok)` from inside the loop unconditionally, so the first *decline*
  ends the walk.
- Building the chain in reverse (`for i := len(handlers) - 1; i >= 0; i--`), which
  inverts the priority order.
- Letting `First` and `Chain` disagree because only one of them skips nil handlers.
