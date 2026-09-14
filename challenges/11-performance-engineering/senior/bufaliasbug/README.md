# The Result That Belongs To The Pool

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Encoding through a pool made the hot path allocation-free, and it also made the output nondeterministic. Records come back correct one at a time; encode a batch and every entry in the batch is a copy of the last one, or worse, of whatever the next caller wrote. The bytes handed to the caller are still owned by the pool.

## Task

Fix the single planted bug in [bufaliasbug.go](bufaliasbug.go):

1. Find and fix the one bug so a returned slice stays valid after later `Encode` calls.
2. The buffer must still be returned to the pool — the fix is not "stop pooling".
3. Mutating the returned slice must not corrupt the pooled buffer.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Encode(p, 1, "a")
Output: "1:a"
```

**Example 2:**

```
Input:  first := Encode(p, 1, "a"); Encode(p, 2, "b"); first
Output: "1:a"
```

**Example 3:**

```
Input:  EncodeAll(p, [1 2 3], ["a" "b" "c"])
Output: ["1:a" "2:b" "3:c"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Ownership at the `Put` boundary** | After `Put` the buffer belongs to the pool; any slice still pointing at it is a dangling reference. |
| 2 | **Slices alias, they do not copy** | `out := b` copies a header of three words, not a byte of data. |
| 3 | **Copy once at the boundary** | One clone per call still beats one growth-doubling append chain per call. |

## Hint

`out` and `b` are two names for the same backing array.

## Validate

```bash
make verify
```
