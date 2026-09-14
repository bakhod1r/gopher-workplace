# The Call Tree Reports More Cycles Than Were Sampled

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The flame graph is unusable: the root's cumulative total is larger than the number of cycles the capture contains, and the inflation grows with depth. Frames one level down look plausible, frames six levels down claim several times the machine's capacity. Somewhere on the way up the tree a frame's own cycles are added more than once.

## Task

Fix the single planted bug in [cumcyclecountbug.go](cumcyclecountbug.go):

1. Find and fix the one bug so the root's cumulative total equals the sum of every `Flat` in the tree.
2. `Cum` must stay a single linear walk — one visit per node, no allocation.
3. `Self` and the nil handling keep their current behaviour.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Cum(&Node{Flat: 3})
Output: 3
```

**Example 2:**

```
Input:  Cum(root{Flat:1, children: a{Flat:2, child c{Flat:4}}, b{Flat:8}})
Output: 15
```

**Example 3:**

```
Input:  Cum(nil)
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Flat versus cumulative** | Flat is sampled in the frame; cumulative is flat plus everything the frame called. |
| 2 | **Recursive totals** | A recursive call already returns the subtree total — adding parts of it again double counts. |
| 3 | **Invariant checking** | The root total must equal the sum of all flats; a profiler that breaks this is reporting fiction. |

## Hint

Look at what `Cum(c)` has already included by the time it returns.

## Validate

```bash
make verify
```
