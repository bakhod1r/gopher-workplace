# Deploy Fence

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

A rollout runs in waves. Every step in a wave is independent — drain a node, warm a cache, flip a flag — so the fence starts them all at once and the controller waits for `Run` to return before starting the next wave. The return of `Run` *is* the safety guarantee: if it returns while any step is still running, wave *N+1* lands on top of wave *N* and the deploy corrupts itself.

The code in [deployfence.go](deployfence.go) compiles and usually looks right on small waves. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Run` so that:

1. Every step has returned by the time `Run` returns — including slow steps.
2. `Completed()` reports exactly the number of steps run.
3. A wave of 50_000 steps is fully fenced, four rounds in a row.
4. No goroutine outlives the wave.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
f.Run(a, b, c); f.Completed()   => 3
```

**Example 2:**

```
f.Run()                          => returns immediately, Completed() => 0
```

**Example 3:**

```
f.Run(slow, slow); every slow step has returned before Run returns
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`sync.WaitGroup` counter** | `Wait` returns when the counter hits zero — including a zero it should never have seen. |
| 2 | **Where `Done` belongs** | At the *end* of the work, and `defer` is what makes that survive a panic. |
| 3 | **Panic-safety is not early release** | Releasing the counter up front is panic-safe and useless: it releases the fence too. |
| 4 | **`sync/atomic` counters** | `atomic.Int64` makes the completion count race-free, but says nothing about ordering. |

## Hint

The goroutine releases the counter before it does the work. What is `Wait` then waiting for — and what does `defer` buy that this does not?

## Validate

```bash
make verify
go test -race ./...
```
