# Falling Through to the End of the Line

## Intuition

A chain of responsibility with no terminal handler has an undefined outcome, and
undefined outcomes leak out as zero values. Adding an always-answering handler at the
end turns the walk into a total function: every request produces a response, and the
only question is who produced it.

The terminal handler is special in one way — its bool is advisory. A middle-of-the-chain
handler declines by returning `false`; the terminal one has nowhere to decline *to*, so
the chain uses its response regardless. Settling it once in `New` (substituting the
built-in when the caller passed nil) keeps `Handle` free of nil checks.

## Approach

1. `New` copies the handler slice with `slices.Clone` and stores it.
2. If `terminal` is nil, store a `HandlerFunc` answering `NotFound`.
3. `Handle` ranges over the stored handlers, skipping nil entries, and returns the
   response of the first that claims.
4. Falling out of the loop, call the terminal handler and return its response,
   discarding the bool.

## Solution

```go
func New(handlers []Handler, terminal Handler) *Chain {
	if terminal == nil {
		terminal = HandlerFunc(func(Request) (Response, bool) { return NotFound, true })
	}
	return &Chain{handlers: slices.Clone(handlers), terminal: terminal}
}

func (c *Chain) Len() int { return len(c.handlers) }

func (c *Chain) Handle(req Request) Response {
	for _, h := range c.handlers {
		if h == nil {
			continue
		}
		if resp, ok := h.Handle(req); ok {
			return resp
		}
	}
	resp, _ := c.terminal.Handle(req)
	return resp
}
```

`slices.Clone` needs `"slices"` in the imports; `append([]Handler(nil), handlers...)`
is the equivalent without it.

## Walkthrough

`TestTerminalRunsOnlyWhenNobodyClaims` counts terminal invocations. `/api/x` is claimed
by the first prefix handler, so the loop returns before the terminal line is ever
reached and the counter stays at 0 — an implementation that computes the terminal
response up front "so it's ready" fails here, and in production would send a 500 page
render on every successful request.

`TestTerminalAnswersEvenWhenItDeclines` supplies a terminal returning `false`. Because
`Handle` discards that bool, the teapot response still comes back; a `if resp, ok :=
c.terminal.Handle(req); ok` guard would fall off the end and return a zero `Response`,
which is the exact hole this design removes.

`TestNewCopiesTheHandlers` overwrites `hs[0]` after construction. With `slices.Clone`
the chain still routes `/api/x` to the original handler; storing the caller's slice
directly lets an unrelated later write re-route live traffic.

## Pitfalls

- Storing `handlers` directly instead of cloning: `New` then shares mutable state with
  its caller.
- Calling the terminal handler before the loop, or in a `defer`, so it runs for every
  request.
- Honouring the terminal handler's bool, which reintroduces the zero-`Response` hole.
- Substituting the built-in terminal inside `Handle` rather than in `New`, so the nil
  test runs on every request and `Len`/`Handle` can disagree about the chain's shape.
- Forgetting the `nil` element check and panicking on a chain assembled from a
  partially populated slice.
- Counting the terminal handler in `Len`, which makes `New(nil, term).Len()` report 1.
