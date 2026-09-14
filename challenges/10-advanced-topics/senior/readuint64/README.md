# Decode A Field At An Offset

**Level:** senior
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A record decoder pulls fixed-width fields out of a packet at known offsets. A malformed packet that is a few bytes short must be rejected, not turned into an index-out-of-range panic in the middle of a request.

## Task

Implement [readuint64.go](readuint64.go):

1. Read the little-endian uint64 at byte offset `off` in `b`.
2. Report false when the eight bytes do not fit, including negative offsets.
3. Do not allocate.

Replace the stub body in [readuint64.go](readuint64.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Uint64At(b, 8) with 24 bytes
Output: value, true
```

**Example 2:**

```
Input:  Uint64At(b, 9) with 10 bytes
Output: 0, false
```

_Explanation:_ Only one byte remains.

**Example 3:**

```
Input:  Uint64At(b, -1)
Output: 0, false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Overflow-free bounds checks** | `off+8 > len(b)` is the right shape once `off` is known non-negative. |
| 2 | **encoding/binary** | `LittleEndian.Uint64` reads directly out of the slice with no temporary. |
| 3 | **Untrusted input** | A short buffer is data, not a programming error, so it deserves a value not a panic. |

## Hint

Reject `off < 0` first, then check that eight bytes fit.

## Validate

```bash
make verify
```
