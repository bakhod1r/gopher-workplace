# A Fixed Set of Workers

**Level:** junior  
**Topic:** 06-design-patterns-in-go — object pool

## Context

Building a worker is expensive — it warms a cache and opens a handle — so the
service builds a fixed number of them at start-up and lends them out. Nothing is
created on demand: if all of them are busy the caller is told so and backs off,
which is what keeps the process from opening ten thousand handles under load.

## Task

Implement the stub(s) in [poolworker.go](poolworker.go):

1. `Worker.Do` — run a job, count it in `Jobs`, and return `"w<ID>:<job>"`.
2. `NewWorkerPool(n)` — build `n` workers with IDs `1..n`, all free; `n < 1`
   gives an empty pool.
3. `Size` and `Available` — workers owned, and workers free right now.
4. `Acquire` — hand out the most recently released free worker, or
   `(nil, false)` when none is free. It never blocks and never grows the pool.
5. `Release` — put a worker back, ignoring `nil` and ignoring a release that
   would take the free count past `Size`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  p := NewWorkerPool(3); w, ok := p.Acquire()
Output: ok == true, p.Available() == 2, p.Size() == 3
```

**Example 2:**

```
Input:  p := NewWorkerPool(1); p.Acquire(); w, ok := p.Acquire()
Output: nil, false      // exhausted, and the pool does not grow
```

**Example 3:**

```
Input:  a, _ := p.Acquire(); b, _ := p.Acquire(); p.Release(a); p.Release(b)
        got, _ := p.Acquire()
Output: got == b        // last in, first out
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Object pool** | A pool owns a fixed set of expensive objects and lends them; construction happens once, at start-up. |
| 2 | **Bounded resources** | Refusing to grow is the feature. `(nil, false)` pushes back-pressure onto the caller instead of onto the machine. |
| 3 | **Slice as a stack** | `free[len-1]` plus a re-slice is a LIFO in two lines, and reusing the hottest worker is friendlier to caches. |
| 4 | **Pointer identity** | Workers are lent as `*Worker`, so the caller's `Do` calls mutate the object the pool will hand out next. |
| 5 | **Guarding the invariant** | `Release` is called by users who may double-release; the pool, not the caller, defends `Available() <= Size()`. |
| 6 | **Zero value** | The zero `WorkerPool` owns nothing, so `Acquire` on it must fail rather than panic. |

## Hint

`Available` is not a counter you maintain separately — it is a property of the
free list you already have.

## Validate

```bash
make verify
```
