# Commit Watermark

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

Every appended record publishes the new committed offset; the replication loop reads it constantly. The update is lock-free and the type is correct — but the append path shows one small heap allocation per record in the profile, and the GC rate tracks write throughput exactly.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [boxedcounter.go](boxedcounter.go) so that:

1. `Get` returns the newest offset, and 0 before the first `Set`.
2. `Set` allocates zero times per call.
3. `Get` allocates zero times per call.
4. 100_000 appends with a reader per core stay race-free.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  zero value
Output: Get() = 0
```

**Example 2:**

```
Input:  Set(42)
Output: Get() = 42
```

**Example 3:**

```
Input:  Set(1); Set(2); Set(3)
Output: Get() = 3
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `atomic.Value` stores an `any` | Storing an `int64` converts it to an interface, and any value that does not fit the runtime's small-integer cache is heap-allocated. |
| 2 | Typed atomics exist | `atomic.Int64` stores the word itself: no interface, no allocation, no type assertion on the read path. |
| 3 | Allocation is a concurrency cost | Per-operation garbage on a hot path shows up as GC pressure and tail latency, not as a wrong answer. |
| 4 | `AllocsPerRun` as a contract | A budget of zero is a test, not a comment — it fails the moment someone boxes a value again. |

## Hint

`Store` takes `any`. Work out what happens to an `int64` on its way into that parameter.

## Validate

```bash
make verify
```
