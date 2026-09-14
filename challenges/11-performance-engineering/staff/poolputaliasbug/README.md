# The Pool Hands The Same Bytes To Two Callers

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Records encoded through a pooled buffer come back correct and then change. A batch of three ends up holding three views of one buffer, and under concurrency two goroutines write into the same bytes at once — the pool handed the buffer to the next caller while the previous one was still holding it.

## Task

Fix the single planted bug in [poolputaliasbug.go](poolputaliasbug.go):

1. Find and fix the one bug so the returned bytes are not the pooled buffer.
2. The buffer must still go back to the pool, keeping its grown capacity.
3. The call must allocate at most once — the returned copy, and nothing else.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Encode("a","1")
Output: "a:1"
```

**Example 2:**

```
Input:  first := Encode("a","1"); Encode("b","2")
Output: first is still "a:1"
```

**Example 3:**

```
Input:  three Encodes collected
Output: ["a:1" "b:2" "c:3"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Put` publishes the buffer** | From that moment any goroutine may `Get` it; anything you still hold is shared. |
| 2 | **Return a value, pool the storage** | Copy out what the caller keeps, recycle what it does not see. |
| 3 | **Aliasing under concurrency** | The same bug that corrupts a batch sequentially is a data race in a server. |

## Hint

What is returned and what is put back are the same memory.

## Validate

```bash
make verify
```
