# A Goroutine Per Read

**Level:** staff  
**Topic:** 06-design-patterns-in-go — futures and promises

## Context

`Then` derives a future from another one: when the source resolves, `fn` runs and
its result becomes the derived future's value. The handler code reads that derived
future the way handler code reads anything — several times, from several
goroutines, and often inside a loop.

Two symptoms show up together. The goroutine count tracks *read* volume rather
than work volume, climbing whenever an upstream is slow. And `fn` — which the
team assumed ran once per chain — shows up in traces once per read, doing its
side effects each time.

Deriving is a one-time act. Reading is not.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[futurechainbug.go](futurechainbug.go). Find it and fix it.

Required behaviour of `Get`:

- returns the chain's value and error, waiting for the source and for `fn`;
- **`fn` runs exactly once** per chain, no matter how many readers there are or
  how often they read;
- reading an already-resolved chain is **free**: no goroutine, no allocation (the
  graded test measures allocations);
- 300 concurrent readers of an unresolved chain share **one** propagation, not
  300 (the second graded test counts goroutines);
- an error from the source short-circuits: `fn` is not called.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
c := Then(f, upper); f.Resolve("ok", nil); c.Get(); c.Get()
Output: "OK", nil both times — fn ran once
```

**Example 2:**

```
testing.AllocsPerRun(2000, func(){ c.Get() })   // chain already resolved
Output: 0
```

**Example 3:**

```
300 goroutines call c.Get() on an unresolved chain
Output: 300 readers plus one propagation — not 600 goroutines
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Derived futures** | A chain is a *value* that resolves once, not a recipe re-run per reader. Its identity is the resolution, not the computation. |
| 2 | **Read paths must be free** | Reading a settled value should cost a channel receive. Anything started on the read path is multiplied by read volume. |
| 3 | **`sync.Once` for one-time work** | Exactly the primitive for "start the propagation, whoever gets here first" — and it stays cheap on the millionth call. |
| 4 | **Idempotence vs exactly-once** | `Resolve` is idempotent, so extra propagations produce the right *value* — which is why the bug survives correctness tests while `fn`'s side effects double. |
| 5 | **Goroutines are not free** | Each one is a stack plus everything it captures, parked until the source resolves. Per-read spawning turns slow upstreams into memory growth. |
| 6 | **Closures under `sync.Once`** | `once.Do(func(){ … })` does not allocate when the closure cannot escape — so the fix keeps the zero-allocation read. |
| 7 | **Measuring the invariant** | A call counter for `fn`, `AllocsPerRun` for the read path, `NumGoroutine` for the fan-out: three cheap assertions that pin the whole contract. |

## Hint

`propagate` should run once per chain. Count how many times `Get` can start it.

## Validate

```bash
make verify
```
