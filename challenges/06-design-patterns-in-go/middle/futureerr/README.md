# A future that can fail

**Level:** middle  
**Topic:** 12-design-patterns-in-go — futures and promises

## Context

A future that carries only a value forces every failure through the zero value:
`Get()` returns `0` and the caller has to guess whether the work failed or the
answer really was zero. Real asynchronous work fails, so the resolution is a
`(T, error)` pair — the same pair the synchronous call would have returned, just
delivered later.

The write side is separate from the read side. Whoever holds the `Promise`
resolves it, exactly once; everyone holding the `Future` can only read.

## Task

Implement the stubs in [futureerr.go](futureerr.go):

1. `Resolve` — settle the future with the value and error, wake every waiter, and
   report whether this call did the settling. A second call changes nothing and
   returns `false`.
2. `Get` — block until resolved, then return the pair. Repeatable, and safe from
   many goroutines.
3. `TryGet` — never blocks: the resolved pair if there is one, otherwise the zero
   value and `ErrNotReady`.
4. `Done` — has it resolved yet, without waiting.
5. `Go` — run `fn` in its own goroutine and return the future for its result.

Concurrent `Resolve` calls must leave exactly one winner, and the package must be
`-race` clean.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
p, f := New[int](); p.Resolve(7, nil)
f.Get()
Output: 7, nil
```

**Example 2:**

```
p.Resolve("ok", nil); p.Resolve("later", errBoom)
Output: true, then false — and Get() is still ("ok", nil)
```

**Example 3:**

```
f := Go(func() (int, error) { return 0, errBoom })
f.TryGet()   // called immediately
Output: 0, ErrNotReady (or 0, errBoom once fn has finished)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Future / promise split** | Two types over one state: the promise is the only writer, the future is read-only. The API enforces who may resolve. |
| 2 | **Closed channel as a broadcast** | Closing `done` wakes *every* waiter at once and stays woken — a signal a single send cannot give. |
| 3 | **Resolve-once** | `sync.Once` makes the single resolution structural; the bool return says who won without a second flag. |
| 4 | **Happens-before via close** | Writes made before `close(done)` are visible to any goroutine that has observed the close — which is what makes reading `val` after `<-done` race-free. |
| 5 | **Blocking vs polling** | `Get` receives from `done`; `TryGet` and `Done` `select` with a `default`. Same state, two access modes. |
| 6 | **Errors as values** | The error rides with the result instead of being stored on the side, so no caller can forget to check it. |
| 7 | **Generics** | `Future[T]` keeps the value typed; the zero value `var zero T` is how a not-ready result is expressed. |

## Hint

Everything reads from one place: `val`/`err` are written before `close(done)`, and
nobody reads them without first observing that close.

## Validate

```bash
make verify
```
