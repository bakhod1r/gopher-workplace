# Short Records Arrive Padded With Zeros

**Level:** senior  
**Topic:** 08-advanced-topics

## Context

A framing layer copies each record into a fixed-size buffer before handing it on. Records that fill the buffer are fine. Short ones arrive with zero bytes stapled to the end, so a checksum over the record fails, a string comparison fails, and a length field disagrees with the payload. The copy moved the right bytes; the result was sized from the buffer rather than from what was copied.

## Task

Fix the single planted bug in [copybound.go](copybound.go):

1. Find and fix the one bug so the result holds exactly `min(len(src), n)` bytes.
2. Truncation when `src` is longer than `n` must still happen.
3. The result must not alias `src`, and `n <= 0` must still return an empty, non-nil slice.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Fit([]byte("hello"), 3)
Output: "hel"
```

**Example 2:**

```
Input:  Fit([]byte("hi"), 8)
Output: "hi"
```

**Example 3:**

```
Input:  Fit(nil, 4)
Output: ""
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`copy` returns a count** | It moves `min(len(dst), len(src))` elements and tells you which it was. |
| 2 | **Length is the contract** | A buffer's size and a payload's size are different numbers; returning the first for the second is the bug. |
| 3 | **Zero padding is invisible** | Nothing errors; the damage shows up later, in a checksum or a comparison. |

## Hint

`copy` already computed the number this function needs and it is being discarded.

## Validate

```bash
make verify
```
