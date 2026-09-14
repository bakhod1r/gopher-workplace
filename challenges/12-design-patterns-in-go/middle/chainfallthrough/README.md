# Falling Through to the End of the Line

**Level:** middle  
**Topic:** 12-design-patterns-in-go — chain of responsibility

## Context

The router in front of the service has grown a handler per prefix: `/api`,
`/static`, and a few more each quarter. What it never had is a defined answer for
a request nobody wants — those returned the zero `Response`, and clients saw an
empty body with status `0`. The chain now ends in a terminal handler that always
answers, so "unhandled" becomes a real response instead of a hole.

## Task

Implement the stub(s) in [chainfallthrough.go](chainfallthrough.go):

1. Implement `New`, which stores its **own copy** of `handlers` (mutating the
   caller's slice afterwards must not change the chain) and settles the terminal
   handler — a nil `terminal` means the built-in one, which answers `NotFound`.
2. Implement `Len`, the number of non-terminal handlers.
3. Implement `Handle`: walk the handlers in order, return the response of the
   first one that claims the request, skip `nil` entries, and otherwise fall
   through to the terminal handler.

The terminal handler is the end of the line: its response is used whatever its
bool says, and it must not run at all when a handler claimed the request.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New([/api, /static], nil).Handle(Request{Path: "/api/users"})
Output: {200 api}
```

**Example 2:**

```
Input:  New([/api, /static], nil).Handle(Request{Path: "/nope"})
Output: {404 not found}      // the built-in terminal handler
```

**Example 3:**

```
Input:  New(nil, teapot).Handle(Request{Path: "/x"})   // teapot returns ({418 teapot}, false)
Output: {418 teapot}         // the terminal answers even when it declines
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Chain of responsibility** | A chain needs a defined end: either somebody claims the request, or the terminal handler does. |
| 2 | **Fall-through semantics** | "No claim" is a distinct outcome from "claimed with a zero response", and only the bool distinguishes them. |
| 3 | **Defensive copying** | `New` must not alias the caller's slice, or the chain's routing changes behind its back. |
| 4 | **Nil interface values** | A nil `Handler` element must be skipped; calling a method on it panics. |
| 5 | **Default collaborators** | A nil terminal is replaced at construction, so `Handle` never has to test for it. |
| 6 | **Short-circuit evaluation** | Handlers after the winner must not run — they may have side effects. |

## Hint

Settle the terminal handler once, in `New`. `Handle` should have exactly one
`return` for the fall-through case and no nil checks on the terminal.

## Validate

```bash
make verify
```
