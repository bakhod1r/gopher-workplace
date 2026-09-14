# Every Symbol Lookup Allocates A String

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Decoding a capture of ten million samples allocates ten million short-lived strings, and the GC spends more time on them than the decoder spends decoding. Almost every lookup hits, and a hit stores nothing anywhere — the string exists only to be used as a map key and immediately discarded. The compiler can avoid that copy entirely, but only when the conversion cannot outlive the index expression.

## Task

Fix the single planted bug in [mapkeyallocbug.go](mapkeyallocbug.go):

1. Find and fix the one bug so a lookup that hits performs zero allocations.
2. Unrecognised names must still be recorded in the unknown set.
3. The caller's buffer must not be retained.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewTable(["a" "b"]).Lookup([]byte("b"))
Output: 1, true
```

**Example 2:**

```
Input:  Lookup([]byte("zzz")) twice, then Lookup([]byte("qqq"))
Output: false each time, Unknown() == 2
```

**Example 3:**

```
Input:  1000-symbol table, repeated hitting Lookup
Output: AllocsPerRun == 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The `m[string(b)]` optimisation** | The compiler skips the copy when the conversion is written directly in the index expression. |
| 2 | **Escape analysis is not path-sensitive** | If *any* branch can retain the string, it is heap-allocated on every call, including the ones that do not. |
| 3 | **Pay on the rare path** | Materialise the string only where it is actually kept — here, the miss branch. |

## Hint

The key is stored in one branch. What does that force on every other branch?

## Validate

```bash
make verify
```
