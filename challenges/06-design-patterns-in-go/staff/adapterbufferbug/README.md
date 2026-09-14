# One Buffer, Every Caller

**Level:** staff  
**Topic:** 06-design-patterns-in-go — adapter

## Context

The legacy encoder writes into a caller-supplied buffer. The adapter keeps one
scratch buffer on the struct "to keep `Render` allocation-free", and a single
`Adapter` is shared by every request handler.

Under load, responses come back with fragments of other requests' records in them —
`WORKER-15-RECOR` where `WORKER-1-RECORD` was expected — and `-race` reports
concurrent reads and writes on the adapter.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[adapterbufferbug.go](adapterbufferbug.go). Find it and fix it.

The graded test runs **under the race detector** (`make test` passes `-race`) with
16 goroutines rendering through one shared `Adapter`. Every call must return exactly
its own record, and oversized records must still truncate at 256 bytes.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  (&Adapter{E: UpperEncoder{}}).Render("hi")
Output: "HI"
```

**Example 2:**

```
16 goroutines rendering their own records through one Adapter

Want: every result matches its caller's record
Got:  "WORKER-15-RECOR" returned to worker 1
```

**Example 3:**

```
go test -race

Want: ok
Got:  WARNING: DATA RACE — write to a.buf by goroutine 12, read by goroutine 9
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Adapter pattern** | An adapter is usually a value many callers share; anything mutable on it is shared too. |
| 2 | **Scratch state** | Caching a buffer on a shared struct converts a per-call temporary into global mutable state. |
| 3 | **Data races** | Two goroutines writing the same array is a race even when every write is "just" a copy. |
| 4 | **Stack vs heap** | A per-call array is cheap; the compiler keeps it on the stack unless it escapes. |
| 5 | **Race-graded tests** | The interleaved result assertion catches the corruption even where the detector is not running. |
| 6 | **Truncation contract** | Whatever the fix, `Encode` must still be handed a 256-byte destination. |

## Hint

The buffer's lifetime is one call. Its storage should be too.

## Validate

```bash
make verify
```
