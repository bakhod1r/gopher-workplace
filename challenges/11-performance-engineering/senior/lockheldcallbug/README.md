# The Metrics Registry Deadlocks On Its Own Observer

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

An observer was added that reads the counter it was just told about. The whole process now wedges on the first update: `Add` is holding the registry's lock while calling the observer, and the observer is waiting for that same lock. Even without a deadlock, running arbitrary callbacks under a hot lock serialises every writer behind the slowest observer.

## Task

Fix the single planted bug in [lockheldcallbug.go](lockheldcallbug.go):

1. Find and fix the one bug so observers are called with the lock released.
2. The counter update itself must stay under the lock, and the observer list must be read under it.
3. Every observer must still be called once per `Add`, in order.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Observe(fn reading Get(name)); Add("a",1)
Output: the observer sees 1, Add returns
```

**Example 2:**

```
Input:  one observer; Add twice
Output: the observer ran twice
```

**Example 3:**

```
Input:  Add with no observers
Output: Get is 3
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Never call out under a lock** | A callback is code you do not control; it can block, take locks, or call back in. |
| 2 | **Go mutexes are not reentrant** | Re-locking from the same goroutine deadlocks rather than nesting. |
| 3 | **Copy under, act after** | Read the shared state you need while locked, then release and do the slow work. |

## Hint

The unlock is the last statement of the function. It does not need to be.

## Validate

```bash
make verify
```
