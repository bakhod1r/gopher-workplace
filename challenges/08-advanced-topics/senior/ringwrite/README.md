# Keep Only The Newest n

**Level:** senior
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A crash reporter keeps the last few hundred log lines so it can attach them to a report. Appending to a slice and trimming the front reallocates and copies on every line, which is exactly the hot path it must not be on.

## Task

Implement [ringwrite.go](ringwrite.go):

1. Store `v` at the write cursor and advance it, wrapping at the end of the buffer.
2. Once the ring is full, each write overwrites the oldest value.
3. Never grow or reallocate the buffer, and never allocate in `Write`.

Replace the stub body in [ringwrite.go](ringwrite.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  NewRing(3), write 1,2,3
Output: Items() == [1 2 3]
```

**Example 2:**

```
Input:  then write 4, 5
Output: Items() == [3 4 5]
```

_Explanation:_ The two oldest are gone.

**Example 3:**

```
Input:  NewRing(1), write 1, 2
Output: Items() == [2]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Modular cursors** | `(i+1) % len(buf)` wraps without a branch and without bounds trouble. |
| 2 | **Saturating counters** | `n` stops at the buffer length; that is what tells Items whether the ring has wrapped. |
| 3 | **Fixed-capacity structures** | Bounded memory is the point — growing would defeat it. |

## Hint

Store, advance the cursor modulo the length, then bump the count only while it is below the length.

## Validate

```bash
make verify
```
