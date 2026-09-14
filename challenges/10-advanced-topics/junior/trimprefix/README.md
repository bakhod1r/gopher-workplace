# Cut The Prefix Without Copying

**Level:** junior
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A wire decoder strips a fixed tag from millions of small records. Copying the remainder each time doubles the parser's memory traffic for no reason — the bytes are already in the buffer.

## Task

Implement [trimprefix.go](trimprefix.go):

1. Return `b` with `prefix` removed from the front when `b` starts with `prefix`.
2. Return `b` unchanged otherwise, including when `prefix` is longer than `b`.
3. Return a view into `b`, not a copy, and do not allocate.

Replace the stub body in [trimprefix.go](trimprefix.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  TrimPrefix([]byte("id=7"), []byte("id="))
Output: []byte("7")
```

**Example 2:**

```
Input:  TrimPrefix([]byte("id=7"), []byte("no"))
Output: []byte("id=7")
```

_Explanation:_ No match, so nothing is cut.

**Example 3:**

```
Input:  TrimPrefix([]byte("ab"), []byte("abc"))
Output: []byte("ab")
```

_Explanation:_ A prefix longer than the input cannot match.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Reslicing** | `b[n:]` builds a new header over the same array — no copy, no allocation. |
| 2 | **bytes.Equal** | Compares contents; slicing to the prefix length first keeps the comparison in range. |
| 3 | **Length guards** | The length check must come before the slice, or `b[:len(prefix)]` panics. |

## Hint

Guard `len(prefix) <= len(b)` first, then compare and reslice.

## Validate

```bash
make verify
```
