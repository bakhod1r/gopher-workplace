# Round Up To An Alignment

**Level:** staff
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A bump allocator hands out blocks from one large buffer. Every block must start at an address the hardware accepts for its type, so the cursor is rounded up before each hand-out — and a rounding step that silently wraps hands back a pointer inside the header it just wrote.

## Task

Implement [alignup.go](alignup.go):

1. Round `n` up to the next multiple of `align`.
2. Report false when `align` is zero or not a power of two.
3. Report false rather than wrapping when the rounded value would exceed the range of `uintptr`.

Replace the stub body in [alignup.go](alignup.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  AlignUp(9, 8)
Output: 16, true
```

**Example 2:**

```
Input:  AlignUp(8, 8)
Output: 8, true
```

_Explanation:_ An already-aligned value is unchanged.

**Example 3:**

```
Input:  AlignUp(^uintptr(0), 8)
Output: 0, false
```

_Explanation:_ Rounding up would wrap to a small number.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Power-of-two test** | `a & (a-1) == 0` is zero for exactly the powers of two — and for 0, which needs its own check. |
| 2 | **Mask rounding** | `(n + a-1) &^ (a-1)` adds just enough then clears the low bits, with no division. |
| 3 | **Overflow before the fact** | `n > max - mask` is the check that does not itself overflow. |

## Hint

Two guards — power of two, then overflow — and the rounding itself is one expression with `&^`.

## Validate

```bash
make verify
```
