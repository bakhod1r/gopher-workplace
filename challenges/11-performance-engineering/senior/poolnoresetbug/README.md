# Pooled Buffers Hand Back The Previous Record

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Adding a `sync.Pool` removed the per-record allocation, and shortly afterwards the output started containing records glued together: `a=1;b=2;` where only `b=2;` was asked for. Under load the strings get longer and longer, and one customer's record has appeared prefixed to another's. Recycled buffers are being reused without being emptied.

## Task

Fix the single planted bug in [poolnoresetbug.go](poolnoresetbug.go):

1. Find and fix the one bug so each call returns only its own record.
2. Buffers must still be returned to the pool — do not solve it by allocating a fresh buffer per call.
3. Do not change the function signature.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Encode("a","1")
Output: "a=1;"
```

**Example 2:**

```
Input:  Encode("a","1") then Encode("b","2")
Output: "b=2;"
```

**Example 3:**

```
Input:  Encode("a","1") then Encode("b","")
Output: "b=;"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Pools recycle state, not just memory** | Whatever was in the object is still in it when it comes back out. |
| 2 | **Reset on the way out, not on the way in** | `Get` is where the object's state becomes yours; that is the reliable place to clear it. |
| 3 | **Cross-tenant leakage** | A stale pooled buffer does not just corrupt output; it moves one request's bytes into another's. |

## Hint

The buffer that comes out of `Get` is one that a previous call already wrote into.

## Validate

```bash
make verify
```
