# A Six-Byte Header Is Holding A Megabyte

**Level:** senior
**Topic:** 08-advanced-topics

## Context

An ingest service reads a large frame into a pooled buffer and keeps only the short header for the rest of the request. Heap profiles show one megabyte retained per in-flight header, and the headers are six bytes long.

## Task

Fix the single planted bug in [viewretain.go](viewretain.go):

1. Return a prefix that shares nothing with `buf` — neither its backing array nor its spare capacity.
2. Keep the clamping behaviour: `n` above `len(buf)` yields the whole input, `n` below zero yields nothing.
3. Keep the signature and the returned contents exactly as they are.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Head([]byte("hello world"), 5)
Output: []byte("hello"), cap 5
```

**Example 2:**

```
Input:  big := make([]byte, 1<<20); Head(big, 6)
Output: len 6, cap 6, a backing array distinct from big's
```

_Explanation:_ The megabyte must become unreachable once `big` goes out of scope.

**Example 3:**

```
Input:  Head(nil, 3)
Output: len 0, cap 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Slice header vs backing array** | A slice is a pointer, a length, and a capacity; the array behind it is separate and is what the collector tracks. |
| 2 | **Retention through a subslice** | Any live slice keeps its entire backing array alive, however short the slice is. |
| 3 | **Copy as a lifetime boundary** | Copying into a fresh allocation is what severs the reference; reslicing never does. |

## Hint

Look at what `cap` of the result reports, and ask which allocation that number belongs to.

## Validate

```bash
make verify
```
