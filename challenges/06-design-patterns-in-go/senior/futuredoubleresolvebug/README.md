# Resolved Twice

**Level:** senior  
**Topic:** 06-design-patterns-in-go — futures and promises

## Context

The future backs a `Race`: several producers are started, whichever finishes
first wins, and the losers call `Resolve` too. That is by design — the losing
calls are supposed to be no-ops.

It works. It has worked for a year. Then a cache lookup starts returning an empty
body for a miss — a perfectly ordinary result — and the process dies:

```
panic: close of closed channel
```

Only for the requests whose first result happens to be empty.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[futuredoubleresolvebug.go](futuredoubleresolvebug.go). Find it and fix it.

Required behaviour of `Resolve`:

- the first call settles the future, wakes every waiter and returns `true`;
- every later call changes nothing and returns `false` — including when the
  first resolution was `("", nil)`;
- concurrent calls leave exactly one winner and never close the channel twice;
- `Done`, `Get` and `Wait` keep reporting the first resolution.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
f.Resolve("", nil); f.Resolve("late", nil)
Output: true, then false — Get() is ("", nil)
```

**Example 2:**

```
f.Resolve("", errBoom); f.Resolve("", errOther)
Output: true, then false — Get() is ("", errBoom)
```

**Example 3:**

```
8 goroutines call f.Resolve("", nil)
Output: exactly one true, no panic
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Resolve-once** | A future's single resolution is an invariant of the type; the channel close is only its visible half. |
| 2 | **The zero value is data** | `""`, `0`, `nil` are legitimate results. Inferring state from a value cannot distinguish "not set" from "set to nothing". |
| 3 | **Explicit state flags** | A `resolved bool` — or `sync.Once` — answers a question the payload never can. |
| 4 | **Closed-channel panics** | `close` of a closed channel is unrecoverable in practice: it fires on whichever goroutine lost the race, far from the code that caused it. |
| 5 | **Check and act under one lock** | The test and the `close` must be in the same critical section, or two winners both pass the test. |
| 6 | **Losers are normal** | In `Race`, fan-out and retry designs, most `Resolve` calls lose. The API says so by returning a bool rather than erroring. |
| 7 | **Data-dependent bugs** | Correctness that depends on the *value* produces failures nobody can reproduce — until they hit an empty result. |

## Hint

The struct already has the field that knows the answer. `Resolve` writes it and
asks something else.

## Validate

```bash
make verify
```
