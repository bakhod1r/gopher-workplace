# Yesterday's Record Rewrites Itself

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Records are formatted in a loop and collected into a slice for a batched write. The batch arrives with every entry identical to the last one formatted. Printing each record immediately after formatting it shows the right values — the corruption only appears once results are held on to. Every caller is looking at the same bytes.

## Task

Fix the single planted bug in [bufaliasbug.go](bufaliasbug.go):

1. Find and fix the one bug so the returned bytes are not disturbed by later calls.
2. The scratch buffer must still be reused — its capacity may not grow back from zero on every call.
3. Do not change the function signature.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Format("a","1")
Output: "a=1"
```

**Example 2:**

```
Input:  first := Format("a","1"); Format("b","2")
Output: first is still "a=1"
```

**Example 3:**

```
Input:  Format("k","")
Output: "k="
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Returning a slice returns a view** | The caller gets a window onto your array, not a copy of it. |
| 2 | **Who owns the memory** | Reuse and hand-out are opposite promises; a function cannot make both about the same bytes. |
| 3 | **`bytes.Clone` / `append([]byte(nil), b...)`** | One allocation per returned result — still far cheaper than a buffer per call. |

## Hint

Both results point at the same backing array.

## Validate

```bash
make verify
```
