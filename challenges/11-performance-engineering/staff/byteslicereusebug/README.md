# The Reader That Hands Out Its Own Buffer

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The ingest reader decodes newline-delimited records through one reusable scratch buffer, which is why it does not allocate per byte. Its documented contract is that a record stays valid for as long as the caller keeps it. Downstream, the de-duplicator that reads a batch of a hundred thousand records reports that the batch contains a handful of distinct values — all of them suffixes of the last record in the file.

## Task

Fix the single planted bug in [byteslicereusebug.go](byteslicereusebug.go):

1. Make `Next` return a record that survives later reads.
2. The scratch buffer must keep being reused for decoding — do not stop trimming through it.
3. `ReadAll` and `Distinct` must be exact over a payload of 100000 unique records.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  ReadAll([]byte("alpha\nbeta\ngamma"))
Output: ["alpha" "beta" "gamma"]
```

**Example 2:**

```
Input:  r := NewReader([]byte("first\nsecond")); a, _ := r.Next(); r.Next(); string(a)
Output: "first"
```

**Example 3:**

```
Input:  Distinct(payload of 100000 unique records)
Output: 100000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Slice headers alias** | Returning `r.buf` hands out a window on memory the reader keeps writing to. |
| 2 | **Copy at the boundary** | Reuse inside, copy on the way out: the caller cannot see the buffer's lifetime. |
| 3 | **`append([]T(nil), s...)`** | The idiom for a fresh backing array without pulling in another package. |

## Hint

Everything the reader does before the return is fine. The question is what leaves the function.

## Validate

```bash
make verify
```
