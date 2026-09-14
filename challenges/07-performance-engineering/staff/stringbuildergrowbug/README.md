# The Reservation That Counts The Wrong Thing

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The log encoder joins a record's fields into one string before handing it to the transport. It was written with an explicit reservation so the builder allocates once per record and then writes straight into that buffer. The allocation profile disagrees: the encoder is still the top allocation site, and wide records are worse than narrow ones by more than their size explains.

## Task

Fix the single planted bug in [stringbuildergrowbug.go](stringbuildergrowbug.go):

1. Reserve the exact number of bytes the join will write, before writing any of them.
2. `Join` must keep producing the same string for every input, including the empty and single-field cases.
3. A join must cost at most one allocation, whatever the field count.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Join([]string{"a", "b", "c"}, '|')
Output: "a|b|c"
```

**Example 2:**

```
Input:  SizeOf([]string{"alpha", "beta"})
Output: 10
```

**Example 3:**

```
Input:  AllocsPerRun over Join of 512 twelve-byte fields
Output: 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`strings.Builder.Grow`** | Grow reserves bytes, not elements; reserving too few means the builder doubles its way to the real size. |
| 2 | **Amortised growth is still allocation** | Doubling from 512 bytes to 6KB is a handful of allocations and a handful of copies, per record. |
| 3 | **`testing.AllocsPerRun`** | An allocation ceiling turns "it feels allocation-free" into a number the test can hold you to. |

## Hint

There is already a function in this file that computes the number the reservation wants.

## Validate

```bash
make verify
```
