# The Counter Panics On 32-bit Builds

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The service is fine on every developer machine and crashes on the 32-bit ARM build with "unaligned 64-bit atomic operation". The counters are perfectly ordinary `int64` fields; what put them at an odd offset is the single `bool` declared above them. On a 32-bit platform the field after a one-byte flag starts four bytes in, and a 64-bit atomic on a 4-byte boundary is undefined. On amd64 the compiler's padding hides it completely, so the crash only ever appears on the architecture nobody develops on.

## Task

Fix the single planted bug in [atomicpaddingbug.go](atomicpaddingbug.go):

1. Find and fix the one bug so the 64-bit counters lead the struct: `hits` at offset 0, `misses` at a multiple of 8.
2. The `enabled` flag must stay a field of `Stats` and keep working.
3. Counting behaviour must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  unsafe.Offsetof(s.hits)
Output: 0
```

**Example 2:**

```
Input:  Hit, Hit, Miss
Output: Hits 2, Misses 1
```

**Example 3:**

```
Input:  8 goroutines × 1000 Hits
Output: 8000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Field order sets alignment** | A struct's layout follows declaration order; a small field before a 64-bit one can misalign it. |
| 2 | **The 64-bit atomic rule** | The first word of an allocated struct is 64-bit aligned; everything after depends on what you put in front. |
| 3 | **`atomic.Int64`** | The typed API carries its own alignment guarantee and removes the whole class of bug. |

## Hint

Put the wide fields where the alignment is guaranteed.

## Validate

```bash
make verify
```
