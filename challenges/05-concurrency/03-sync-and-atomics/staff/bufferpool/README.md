# Pooled Log Frame Encoder

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

Every log line is rendered into a wire frame before it is shipped. Rendering allocated a scratch buffer per line and dominated the profile, so the scratch space moved to a `sync.Pool`. The API contract did not change: the frame `Encode` returns belongs to the caller.

Since the pooling change, log lines occasionally arrive at the collector containing a *different* record than the one that was logged.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [bufferpool.go](bufferpool.go) so that:

1. `Encode` returns the framed record.
2. A returned frame is never modified by later `Encode` calls.
3. Two frames never share a backing array.
4. The scratch buffer still comes from the pool: at most one allocation per call — the frame itself.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  Encode("hello")
Output: <hello>
```

**Example 2:**

```
Input:  Encode("")
Output: <>
```

**Example 3:**

```
Input:  a := Encode("one"); b := Encode("two")
Output: a is still <one>
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `Put` transfers ownership | After `Put`, the object may be handed to any goroutine at any moment. Every reference you keep is a use-after-free in spirit. |
| 2 | Aliasing across the pool boundary | Returning `*buf` hands the caller a window onto memory the pool now owns. |
| 3 | Pool objects are per-P | The same goroutine usually gets the same buffer straight back, which is why this reproduces instantly and locally. |
| 4 | Pool what is scratch, copy what escapes | The allocation you remove must be the one that does not outlive the call. |

## Hint

Read the two statements in order and ask which one the caller's slice header still points into.

## Validate

```bash
make verify
```
