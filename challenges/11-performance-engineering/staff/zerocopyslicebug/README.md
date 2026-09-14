# The Zero-Copy View That Overwrites Its Neighbour

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The frame decoder stopped copying: it hands each consumer a view into the shared read buffer instead of its own slice, which took the decoder off the top of the allocation profile. Since then a consumer that appends a trailer byte to the chunk it was given has been corrupting the frame that follows it — intermittently in staging, and only for frames that are not the last one in the buffer.

## Task

Fix the single planted bug in [zerocopyslicebug.go](zerocopyslicebug.go):

1. Hand out views that cannot grow into the bytes that follow them.
2. Chunks must still alias the parent — writing through a chunk must still be visible in the parent buffer, and no copy may be made.
3. At a hundred thousand chunks, appending to any chunk must leave every other chunk and the parent byte-identical.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Chunk([]byte("abcdef"), 2)
Output: ["ab", "cd", "ef"]
```

**Example 2:**

```
Input:  cs := Chunk([]byte("abcdef"), 2); append(cs[0], 'Z'); cs[1]
Output: "cd"
```

**Example 3:**

```
Input:  Spare(Chunk([]byte("abcdef"), 2)[0])
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Capacity outlives length** | `buf[i:end]` keeps every byte from `i` to `cap(buf)` reachable, so an append writes in place. |
| 2 | **The three-index slice** | `a[low:high:max]` caps the capacity, so an append past the end must allocate instead of overwriting. |
| 3 | **Ownership at an API boundary** | Zero-copy is a contract: the caller may append, so the view you hand out has to be unable to reach anything else. |

## Hint

`len` is right on every chunk. Check `cap`.

## Validate

```bash
make verify
```
