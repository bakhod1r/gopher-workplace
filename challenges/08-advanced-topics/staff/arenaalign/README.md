# The Arena Hands Back Regions On Odd Addresses

**Level:** staff  
**Topic:** 08-advanced-topics

## Context

A bump allocator carves regions out of one backing array. After a one-byte region is taken, the next eight-byte region starts at offset 1 — so a value that needs an eight-byte boundary is stored across one. On amd64 the loads still work and nobody notices; on a platform with stricter alignment rules, or for a 64-bit atomic, it faults. The allocator is handed the alignment it must satisfy and ignores it.

## Task

Fix the single planted bug in [arenaalign.go](arenaalign.go):

1. Find and fix the one bug so every region starts at an offset that is a multiple of `align`.
2. Padding inserted to reach that offset counts as consumed, and a request that no longer fits must still report `false` and consume nothing.
3. Carving must not allocate — the backing array is the only allocation.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  b := NewBump(64); b.Carve(1, 1); b.Carve(8, 8)
Output: a region at offset 8, true
```

**Example 2:**

```
Input:  b := NewBump(64); b.Carve(8, 8)
Output: a region at offset 0, true
```

**Example 3:**

```
Input:  b := NewBump(8); b.Carve(1, 1); b.Carve(8, 8)
Output: nil, false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Rounding up to a power of two** | `(x + a - 1) &^ (a - 1)` is the branch-free form, and it is why `align` must be a power of two. |
| 2 | **Padding is consumed space** | The bytes skipped are gone; an allocator that pretends otherwise overruns its own array. |
| 3 | **Check the bound after padding** | Rounding up can push the start past the end, so the fit test must run on the padded offset. |

## Hint

The cursor is used as the start of the region without being adjusted first.

## Validate

```bash
make verify
```
