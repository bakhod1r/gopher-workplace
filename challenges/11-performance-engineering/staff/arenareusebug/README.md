# One Sample's Scratch Space Overwrites The Next One

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The sample collector carves its scratch space out of one preallocated block so a capture allocates nothing on the heap. It worked until a call site started appending to the region it was handed. Now stack strings come back shredded: the tail of one stack appears in the middle of another, and the corruption moves whenever the order of collection changes.

## Task

Fix the single planted bug in [arenareusebug.go](arenareusebug.go):

1. Find and fix the one bug so growing a region cannot write into a region handed out later.
2. `Alloc` must still hand out bytes from the block itself, with no heap allocation.
3. `Used` accounting and the refusal to allocate past the end of the block must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  a := NewArena(32); a.Alloc(5)
Output: a 5-byte region, a.Used() == 5
```

**Example 2:**

```
Input:  first := a.Alloc(4); second := a.Alloc(4); copy(second, "keep"); append(first, "stomp"...)
Output: second is still "keep"
```

**Example 3:**

```
Input:  NewArena(4).Alloc(5)
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A slice's capacity is reach** | `s[a:b]` keeps every byte to the end of the array, and `append` will write into it. |
| 2 | **Full slice expressions** | `s[a:b:c]` sets the capacity, so appending past `b` must copy instead of overwrite. |
| 3 | **Bump allocation** | Regions are neighbours in one array; the only thing separating them is the bound you hand out. |

## Hint

Where does `append` go when the region is full?

## Validate

```bash
make verify
```
