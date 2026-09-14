# The Permit That Never Comes Back

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The semaphore bounds concurrent upstream calls to sixteen. Under normal traffic it works for weeks. During an upstream incident every call errors, and after sixteen errors the service stops making requests entirely — no panic, no log line, just a queue that never drains. The permits went out on the error path and did not come back.

## Task

Fix the single planted bug in [semaphorereleasebug.go](semaphorereleasebug.go):

1. Find and fix the one bug so a permit is returned when `fn` fails.
2. The error must still be returned to the caller unchanged.
3. The success path must keep working, releasing exactly one permit.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Do(s, failing task) on NewSemaphore(2); s.Available()
Output: 2
```

**Example 2:**

```
Input:  three failing tasks through NewSemaphore(1); s.Available()
Output: 1
```

**Example 3:**

```
Input:  RunAll over two ok and two failing tasks
Output: 2 failures, all permits free
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Every acquire needs a matching release** | Including the early-return path, which is the one that gets forgotten. |
| 2 | **`defer` pairs the release with the acquire** | One line right after `Acquire` covers every exit, panics included. |
| 3 | **Permit exhaustion looks like a hang** | Nothing crashes; throughput just goes to zero. |

## Hint

Count the exits from `Do`. How many of them release?

## Validate

```bash
make verify
```
