# Non-Blocking Future Reads

**Level:** junior  
**Topic:** 12-design-patterns-in-go — futures and promises

## Context

A status endpoint reports on jobs in flight. It must answer immediately: if the
result is ready it shows it, and if it is not it says "still running". A blocking
`Get` is exactly the wrong tool there, so the future grows two non-blocking reads
next to it.

## Task

Implement the stub(s) in [futuredone.go](futuredone.go):

1. `New`, `Resolve`, `Get` — the ordinary future: settle once, wake every waiter.
2. `IsDone` — report whether the future has settled, without ever blocking.
3. `TryGet` — return `(value, true)` when settled, and `(zero, false)` otherwise,
   again without ever blocking.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
f := New[int]()
Input:  f.IsDone(), f.TryGet()
Output: false, (0, false)
```

**Example 2:**

```
f := New[string]()
f.Resolve("ok")
Input:  f.IsDone(), f.TryGet()
Output: true, ("ok", true)
```

**Example 3:**

```
f := New[int]()
go func() { time.Sleep(30 * time.Millisecond); f.Resolve(1) }()
Input:  poll f.IsDone() until true, then f.TryGet()
Output: false … false, then (1, true)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Futures and promises** | The same handle serves a blocking read and a poll; only the wait strategy differs. |
| 2 | **`select` with `default`** | A `select` whose `default` arm is taken when no case is ready is the standard non-blocking channel peek. |
| 3 | **Channel close as a broadcast** | The closed completion channel is always ready, so the peek turns into "has it settled?". |
| 4 | **Zero values** | `TryGet` on an unsettled future must return the zero `T`, not a partially written one. |
| 5 | **`sync.Once`** | Settle-once semantics; `close` on a closed channel panics. |
| 6 | **Multiple return values** | `(T, bool)` is Go's idiom for "here is the value, and whether there was one". |

## Hint

`IsDone` and `TryGet` differ only in what they return — both ask the completion
channel the same question, and neither may wait for the answer.

## Validate

```bash
make verify
```
