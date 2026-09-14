# Emit Lines Without A Buffer Per Line

**Level:** senior
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A metrics exporter writes thousands of lines per scrape. Returning a fresh string from each row makes one allocation per row; appending into a buffer the caller keeps makes zero after the first scrape has sized it.

## Task

Implement [linebuf.go](linebuf.go):

1. Append each row and a newline to `dst`.
2. Return the extended slice — `dst` may already hold data that must be kept.
3. Allocate nothing when `dst` has enough spare capacity.

Replace the stub body in [linebuf.go](linebuf.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Lines(nil, []string{"a","bc"})
Output: "a\nbc\n"
```

**Example 2:**

```
Input:  Lines([]byte("head:"), []string{"x"})
Output: "head:x\n"
```

_Explanation:_ Existing content is preserved.

**Example 3:**

```
Input:  Lines(buf[:0], rows) with cap 256
Output: 0 allocations
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The append-to-dst idiom** | Taking and returning the destination lets the caller own the buffer's lifetime. |
| 2 | **append of a string to []byte** | `append(b, s...)` is a special case the compiler compiles to a copy. |
| 3 | **Amortised reuse** | One warm-up allocation then none, as long as the caller resets with `dst[:0]`. |

## Hint

Two appends per row. The function only ever adds to what it was given.

## Validate

```bash
make verify
```
