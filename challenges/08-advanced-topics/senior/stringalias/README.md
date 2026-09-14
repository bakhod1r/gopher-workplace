# The String Changes After The Buffer Is Reused

**Level:** senior  
**Topic:** 10-advanced-topics

## Context

A decoder reuses one read buffer per record and hands out the field it parsed as a string. Strings are immutable, so callers keep them, put them in maps, log them later — and the logs come out holding whatever the *last* record contained. Nothing reassigned those strings. Their bytes were never theirs.

## Task

Fix the single planted bug in [stringalias.go](stringalias.go):

1. Find and fix the one bug so the returned string survives later writes to `b`.
2. The returned string must not point into the caller's buffer.
3. Empty and nil inputs must still return `""`.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Snapshot([]byte("alpha"))
Output: "alpha"
```

**Example 2:**

```
Input:  buf := []byte("alpha"); s := Snapshot(buf); copy(buf, "OMEGA")
Output: s is still "alpha"
```

**Example 3:**

```
Input:  Snapshot(nil)
Output: ""
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`unsafe.String` does not copy** | It builds a header over bytes someone else owns and can still write to. |
| 2 | **Immutability is a promise about the bytes** | Break it and every string invariant — map keys, comparisons, caching — breaks with it. |
| 3 | **Where the boundary is** | Zero-copy is sound inside a read-only window; at the point where the value escapes the buffer's lifetime, copy. |

## Hint

Ask who owns the bytes the returned header points at.

## Validate

```bash
make verify
```
