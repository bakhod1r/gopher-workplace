# Future Value

**Level:** junior  
**Topic:** 06-design-patterns-in-go — futures and promises

## Context

A request handler kicks off a slow lookup and carries on with other work. It needs
a handle it can hold now and read later: the producer settles the handle once when
the answer arrives, and every consumer that asks for the value waits until it is
there. That handle is a future.

## Task

Implement the stub(s) in [futurevalue.go](futurevalue.go):

1. `New` — return an unresolved `Future[T]` with its completion channel built.
2. `Resolve` — record the value and wake every waiter. Only the first call settles
   the future; later calls are ignored and must not panic.
3. `Get` — block until the future is resolved, then return the value. Repeated
   `Get` calls return the same value without waiting.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
f := New[int]()
f.Resolve(7)
Input:  f.Get()
Output: 7
```

**Example 2:**

```
f := New[string]()
go func() { time.Sleep(50 * time.Millisecond); f.Resolve("late") }()
Input:  f.Get()
Output: "late"   // returns only once the producer resolved
```

**Example 3:**

```
f := New[int]()
f.Resolve(1)
f.Resolve(2)
Input:  f.Get()
Output: 1        // the first Resolve wins
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Futures and promises** | A future is a read handle for a value that is settled once, by someone else, at some later point. |
| 2 | **Channel close as a broadcast** | A receive on a closed channel returns immediately, forever, for every goroutine — the standard "this happened" signal. |
| 3 | **`sync.Once`** | Settle-once semantics need a guard; `close` on an already-closed channel panics. |
| 4 | **Goroutines** | The producer runs on another goroutine, so `Get` must be safe to call before, during, or after `Resolve`. |
| 5 | **Generics** | `Future[T]` stores any value type; the zero `T` is what a never-resolved future would hold. |
| 6 | **Happens-before** | Writing the value *before* closing the channel is what makes the value visible to every waiter. |

## Hint

Do not signal with a value on the channel — one send wakes one receiver. Closing
wakes them all.

## Validate

```bash
make verify
```
