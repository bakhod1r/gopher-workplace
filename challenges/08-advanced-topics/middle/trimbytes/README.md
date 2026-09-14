# Trim Both Ends Without Allocating

**Level:** middle
**Topic:** 08-advanced-topics

## Context

A framing layer strips a two-byte opening marker and a two-byte closing marker from every record it reads. The records arrive in a reused buffer millions of times a second, so the stripped payload must be a window onto that buffer rather than a fresh array.

## Task

Implement [trimbytes.go](trimbytes.go):

1. Remove `prefix` from the front of `b` if it is there, at most once.
2. Remove `suffix` from the back of what remains if it is there, at most once.
3. Return a reslice of `b` — the same backing array — and allocate nothing. A nil `b` returns nil.

Replace the stub body in [trimbytes.go](trimbytes.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Trim([]byte("<<hi>>"), []byte("<<"), []byte(">>"))
Output: []byte("hi")
```

**Example 2:**

```
Input:  Trim([]byte("aaXaa"), []byte("a"), []byte("a"))
Output: []byte("aXa")
```

_Explanation:_ One prefix and one suffix, not as many as match.

**Example 3:**

```
Input:  Trim([]byte("ab"), []byte("ab"), []byte("ab"))
Output: []byte("")
```

_Explanation:_ After the prefix goes there is nothing left for the suffix to match.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Reslicing** | `b[i:j]` moves the pointer and length; no bytes are copied. |
| 2 | **Sharing a backing array** | The result aliases the caller's buffer, so a later write through either one is visible in both. |
| 3 | **Order of operations** | The suffix must be matched against what the prefix step left behind, not against the original. |

## Hint

`bytes.HasPrefix` and `bytes.HasSuffix` answer the two questions; the rest is index arithmetic.

## Validate

```bash
make verify
```
