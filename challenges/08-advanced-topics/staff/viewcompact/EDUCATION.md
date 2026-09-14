# Dropped Rows Keep Their Payloads Alive

## Intuition

Compacting in place moves the survivors down and shortens the slice. The elements above the new length are not removed — they are merely outside the window. Each still holds a slice header pointing at a payload, and the garbage collector scans the backing array, not the length.

## Approach

1. Clear the orphaned tail before returning the shortened slice.

## Solution

```go
clear(rows[n:])
return rows[:n]
```

## Walkthrough

`rows[n:]` is the region from the new length to the old length — exactly the slots whose references the compaction duplicated downward or dropped. `clear` writes the zero value into each, which for `[][]byte` is a nil header, and the payloads become collectable.

Note it must be `rows[n:]` and not `rows[n:cap(rows)]`: the slots between the original length and the capacity were never written by this function, and clearing them would destroy data the caller may still reach through a longer view of the same array.

The allocation test is the other half of the contract. An implementation that builds a fresh `[][]byte` also releases the payloads, and gives up the in-place property the caller is relying on — at 1024 rows per batch that is an allocation per batch for a pass that needs none.

## Pitfalls

- Assuming the collector "knows" the elements are unreachable; reachability is decided by the array, not by your intent.
- The same bug in a stack or queue: popping by decrementing an index leaves the popped element referenced.
- Clearing past the original length, which wipes rows another view of the array still owns.
