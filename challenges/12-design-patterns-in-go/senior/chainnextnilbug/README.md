# The End of the Chain

**Level:** senior  
**Topic:** 12-design-patterns-in-go — chain of responsibility

## Context

The router builds its handler chain once at startup: each handler is wrapped in a
link that knows who to try next, and the head is handed to the request path.
Payments that any rail can take are routed fine. Then a request arrives that
nobody wants — an unsupported currency, an amount over every ceiling — and the
process dies with a nil pointer dereference somewhere inside the routing package.

Every handler in the chain is correct. The problem is what sits *after* the last
one.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[chainnextnilbug.go](chainnextnilbug.go). Find it and fix it.

Required behaviour of `Build`:

- the chain it returns is **always safe to call**, including `Build()` with no
  handlers and `Build(nil, nil)`;
- a request nobody claims returns the zero `Response` and `false`;
- priority order and the stop-at-the-first-claim walk stay as they are;
- nil handlers are dropped when the chain is built.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Build(cash≤100, card≤10000).Handle({Amount: 1000000})

Want: {}, false
Got:  panic: runtime error: invalid memory address or nil pointer dereference
```

**Example 2:**

```
Build().Handle({Amount: 5})

Want: {}, false
Got:  panic — Build returned a nil Handler
```

**Example 3:**

```
Build(cash≤100, wire≤10000).Handle({Amount: 50})
Output: {cash 50}, true      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Chain of responsibility** | A linked chain needs a defined terminator; "the end" is a handler too, not an absence. |
| 2 | **Null object pattern** | `Unhandled` exists so the tail is a real value that declines, removing the nil branch from every link. |
| 3 | **Nil interface values** | A `Handler` that is nil is not a handler — calling `Handle` on it dereferences nothing and panics. |
| 4 | **Seeding a fold** | Building right-to-left is a fold; the seed is the answer for the empty chain, and getting the seed wrong breaks only the empty case and the fall-off case. |
| 5 | **Total functions** | A constructor that can return an unusable value pushes the check onto every caller; returning a safe zero keeps the contract total. |
| 6 | **Failure at the boundary** | The bug is invisible for every request that gets claimed, and fires only on the path nobody exercises in staging. |

## Hint

Every link happily calls `l.next`. Ask what `next` is for the link that was built
first.

## Validate

```bash
make verify
```
