# The Chain That Kept Walking

## Intuition

The loop visits every handler and remembers the most recent claim. That is a perfectly
reasonable "last writer wins" reduction — and it is the exact opposite of a chain of
responsibility, which is defined by *stopping* at the first claim.

Two things go wrong at once. The returned response becomes the answer of the last
claiming handler rather than the first, so a small payment routed over the cheap rail
gets overwritten by the expensive one that would also have accepted it. And, worse,
every handler behind the winner still *ran*. In this domain running is settling: the
money moved once per claiming handler, and only the final response survived to be
reported.

## Approach

1. Recognise that the accumulate-then-return shape cannot express "first wins".
2. Return from inside the loop the moment a handler claims.
3. Leave the `("", false)` fall-through as the value returned after the loop.

## Solution

```go
func (c *Chain) Handle(req Request) (Response, bool) {
	var resp Response
	var handled bool

	for _, h := range c.handlers {
		if h == nil {
			continue
		}
		if r, ok := h.Handle(req); ok {
			return r, true
		}
	}

	return resp, handled
}
```

The declared `resp`/`handled` pair now only carries the unclaimed result; `return
Response{}, false` in their place is equivalent, but the signature and the code outside
the markers stay as they are.

## Walkthrough

`TestLaterHandlersDoNotRunAfterAClaim` records which handlers were entered. With the
bug the trace is `[a b c]`: `b` claims, `c` claims too, and `c`'s response is what comes
back — so the assertion fails on both the route and the trace. With the fix, `b`'s claim
returns immediately and the trace is `[a b]`.

`TestAPaymentIsSettledOnce` is the one that shows why this is not cosmetic. Both
settlers add `req.Amount` to a running total the moment they are called. The buggy walk
charges 140 for a payment of 70 while still returning a plausible-looking response —
the kind of defect that reconciliation finds days later.

`TestClaimWithAZeroResponseStillWins` guards the tempting wrong fix: deciding whether
to keep walking by inspecting the response (`if r != (Response{})`) rather than the
bool. A handler is allowed to claim with an empty payload, and that claim is final.

## Pitfalls

- Keeping the accumulator and adding `break` on the *last* iteration — the earlier
  claiming handlers have already run.
- Breaking on `handled` at the top of the next iteration: one extra handler still runs
  before the check.
- Using the response value, not the bool, as the stop condition.
- Reversing the loop so the "last" claim happens to be the first handler — the order in
  which handlers are consulted is part of the contract, and side effects still fire for
  everyone.
- Collecting all claims and picking `[0]` afterwards: right answer, every handler still
  executed.
- Removing the nil check while restructuring the loop, which turns a sparse chain into a
  panic.
