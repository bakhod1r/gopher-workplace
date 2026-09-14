# The Append API Allocates Even When Given A Buffer

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The function takes a destination buffer precisely so callers in a hot loop can supply one and pay nothing. It ignores it: every call allocates a fresh buffer, renders into that, and returns it. Callers that carefully reuse a 64-byte scratch see one allocation per record anyway, and anything already in their buffer is silently dropped.

## Task

Fix the single planted bug in [scratchescapebug.go](scratchescapebug.go):

1. Find and fix the one bug so the rendering appends into `dst`.
2. Content already in `dst` must be preserved.
3. With a large enough buffer supplied, the call must allocate zero times.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  AppendLabel(nil, "req", 7)
Output: "req-7"
```

**Example 2:**

```
Input:  AppendLabel([]byte("log: "), "req", 1)
Output: "log: req-1"
```

**Example 3:**

```
Input:  AppendLabel(buf[:0], "req", 4242) with cap(buf) == 64
Output: AllocsPerRun == 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The append-style API** | `f(dst, …) []byte` lets the caller own the memory; the callee must actually use it. |
| 2 | **Escape analysis** | A buffer allocated inside and returned must go on the heap; one passed in and returned need not. |
| 3 | **Appending, not replacing** | `dst` may already hold bytes — the contract is to extend it. |

## Hint

`dst` is a parameter that is never read.

## Validate

```bash
make verify
```
