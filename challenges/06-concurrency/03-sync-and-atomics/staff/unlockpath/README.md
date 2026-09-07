# Unlock Path

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The cache sits in front of the object store and refuses entries above a per-entry limit. Rejections are not exceptional — they are frequent, ordinary traffic — so the reject path is as hot as the store path and must leave the cache exactly as usable as it found it.

A lock left held here does not corrupt anything. It simply stops the process: every later cache operation parks forever, and the service goes dark with no error to show for it.

The code in [unlockpath.go](unlockpath.go) compiles and stores entries correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Put` so that:

1. An entry within the limit is stored, replacing any previous entry for that key and keeping `Bytes()` exact.
2. An oversized entry returns `ErrTooLarge` and changes nothing.
3. Every operation after a rejection still works.
4. 32 writers, half of whose entries are rejected, all complete.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
c := NewCache(10); c.Put("a", 4)   => nil, Bytes() == 4
```

**Example 2:**

```
c.Put("b", 40)                      => ErrTooLarge, Len() unchanged
```

**Example 3:**

```
c.Put("b", 40); c.Put("s", 3)       => ErrTooLarge, then nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Every path must unlock** | Including the early returns you add six months after writing the function. |
| 2 | **`defer` pairs with `Lock`** | Written on the next line, it covers every exit, panics included. |
| 3 | **Deadlock has no error** | The service stops responding; nothing is logged, nothing fails. |
| 4 | **Error paths are hot paths** | A rejection here is routine traffic, not an edge case. |

## Hint

Follow the oversized entry through the function. Which statement does it never reach?

## Validate

```bash
make verify
go test -race ./...
```
