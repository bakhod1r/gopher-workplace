# The Counter Locks Correctly And Still Counts Nothing

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A tally that eight workers feed reports zero at the end of every run. The mutex is taken, the increment is under it, `-race` is clean — and the number never moves. The locking is not the problem; the increment is not reaching the counter that `Value` reads.

## Task

Fix the single planted bug in [counterracebug.go](counterracebug.go):

1. Find and fix the one bug so `Inc` mutates the counter it was called on.
2. The mutex protection must remain — concurrent workers must not race.
3. Do not change the tests or the shape of `CountAll`.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  c.Inc() once
Output: c.Value() == 1
```

**Example 2:**

```
Input:  CountAll(50, 1)
Output: 50
```

**Example 3:**

```
Input:  CountAll(1000, 8)
Output: 1000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Value vs pointer receiver** | A value receiver mutates a copy; the caller's struct is untouched. |
| 2 | **Copying a `sync.Mutex`** | The copy has its own lock, so the mutual exclusion is not what you think either. |
| 3 | **`go vet` copylocks** | Passing a lock-containing struct by value is exactly what this check exists to catch. |

## Hint

Compare the receiver of `Inc` with the receiver of `Value`.

## Validate

```bash
make verify
```
