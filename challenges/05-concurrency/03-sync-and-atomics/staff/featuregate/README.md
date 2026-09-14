# Feature Gate Resolution

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Every request asks the gate whether a feature is on. Resolving the answer calls the flag service, so it must happen exactly once per process; `sync.Once` is exactly the primitive for that, and the gate carries one.

The flag service sees one request per *request* of ours, and `-race` reports a write to the cached answer racing with the reads.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [featuregate.go](featuregate.go) so that:

1. `Enabled` returns the resolved answer.
2. `resolve` is called exactly once per gate, however many callers arrive.
3. Later callers reuse the cached answer even if they pass a different resolver.
4. 100_000 calls across every core resolve once and are race-free.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  first call, resolve returns true
Output: true; resolve called once
```

**Example 2:**

```
Input:  five sequential calls
Output: true each time; resolve still called once
```

**Example 3:**

```
Input:  100 concurrent first calls
Output: one resolve, one shared answer
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `Once` carries the state | A `sync.Once` *is* the "has this happened" flag. A fresh one per call has never happened yet. |
| 2 | Once is per-thing, not per-call | It belongs to the object whose initialisation it guards, so it lives in the struct. |
| 3 | `Do` provides happens-before | The function's writes are visible to every later `Do` caller — which is what makes the plain read of `g.enabled` afterwards legal. |
| 4 | Value semantics bite | `sync.Once` is a struct; declaring one locally makes a new one, and copying an existing one duplicates its state. |

## Hint

The struct already has a field for this. Compare it with what `Enabled` actually uses.

## Validate

```bash
make verify
```
