# Building the Chain

**Level:** middle  
**Topic:** 12-design-patterns-in-go — chain of responsibility

## Context

Handlers arrive as configuration: a slice, in priority order, assembled at start-up
from whatever the deployment enables. The runtime wants the classic shape instead —
linked nodes, each one holding the next — so that a subsystem can be handed the
*middle* of the chain and only ever see what comes after it. Turning the slice into
that chain is the job.

## Task

Implement the stub(s) in [chainbuilder.go](chainbuilder.go):

1. Implement `Build`, which links the handlers in slice order and returns the head.
   Nil handlers are dropped, so `Build(nil)` and an all-nil slice both return `nil`.
   Each call builds a fresh chain that does not alias the caller's slice.
2. Implement `Len` and `Next`, both safe to call on a nil `*Link` (the empty chain).
3. Implement `Handle`, which walks from the receiver and returns the answer of the
   first link whose handler claims the request. Links after the winner must not be
   consulted; an empty or unclaiming chain answers `("", false)`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Build([cash, card, wire]).Handle(Request{Kind: "card"})
Output: "charged", true
```

**Example 2:**

```
Input:  Build([cash, card, wire]).Next().Handle(Request{Kind: "cash"})
Output: "", false        // the cash link is behind us
```

**Example 3:**

```
Input:  Build([nil, card, nil]).Len()
Output: 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Chain of responsibility** | Linking the handlers lets any node stand for "the rest of the chain", which a slice index cannot. |
| 2 | **Linked structures** | Building head-first needs a running tail pointer; building tail-first needs a reverse loop. Both are one pass. |
| 3 | **Nil pointer receivers** | Methods on `*Link` are callable with a nil receiver — that is what makes "no more links" need no special case at the call site. |
| 4 | **Slice to graph** | The slice is a build-time input, not the runtime representation; the chain must not depend on it afterwards. |
| 5 | **Guard clauses** | Dropping nil handlers at build time keeps the walk free of nil checks. |
| 6 | **Short-circuiting** | The walk returns from inside the loop; running to the end lets a later link overwrite the answer. |

## Hint

`Handle` on the nil chain is the base case — write it first, and the rest of the
walk needs no `if l.next != nil`.

## Validate

```bash
make verify
```
