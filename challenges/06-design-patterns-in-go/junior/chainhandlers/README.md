# First Handler Wins

**Level:** junior  
**Topic:** 06-design-patterns-in-go — chain of responsibility

## Context

A payments service routes each incoming request past a list of handlers: cash,
card, wire, and whatever the next integration adds. Nobody wants a `switch` that
every team has to edit, so the handlers are values in a slice and the router only
knows one rule — ask them in order, and the first one that claims the request
answers it.

## Task

Implement the stub(s) in [chainhandlers.go](chainhandlers.go):

1. Implement `Chain`, which walks `handlers` in order and returns the answer of
   the first handler that claims the request. Handlers after the winner must not
   be called at all, and a `nil` entry in the slice is skipped rather than
   invoked. When nobody claims, return `("", false)`.
2. Implement `First`, which reports the index of the handler that would claim
   `req`, or `-1` when none would.

The bool is what decides: a handler that claims the request with an empty reply
still wins.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Chain([cash, card, wire], Request{Kind: "card"})
Output: "charged", true
```

**Example 2:**

```
Input:  Chain([cash, card, wire], Request{Kind: "cheque"})
Output: "", false
```

**Example 3:**

```
Input:  First([cash, card, wire], Request{Kind: "wire"})
Output: 2
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Chain of responsibility** | The sender knows only "somebody in this list handles it"; each handler decides for itself whether the request is its business. |
| 2 | **Short-circuiting** | Returning from inside the loop is what makes the first claim final — a loop that runs to the end lets a later handler overwrite the answer. |
| 3 | **Interfaces** | `Handler` is satisfied by a struct (`KindHandler`) and by a function (`HandlerFunc`) alike; the chain never asks which. |
| 4 | **Nil interface values** | A `nil` element of `[]Handler` is a nil interface value; calling a method on it panics, so it has to be tested for. |
| 5 | **Multiple return values** | `(string, bool)` separates "what is the answer" from "is there one"; only the bool is authoritative. |
| 6 | **Slices and iteration order** | The slice order *is* the priority order, so `range` order is part of the contract. |

## Hint

`return` inside the loop, not after it.

## Validate

```bash
make verify
```
