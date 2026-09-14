# The Workers Never Notice The Queue Closed

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Shutdown hangs. `Stop` closes the job channel and waits, and the wait never ends. A goroutine dump shows every worker still parked in its loop — and in a longer-lived process, pools created and stopped over and over leave their workers behind, so the goroutine count only ever climbs.

## Task

Fix the single planted bug in [workerleakbug.go](workerleakbug.go):

1. Find and fix the one bug so every worker exits once the job channel is closed.
2. Jobs submitted before `Stop` must still all run.
3. Do not change `Submit` or `Stop`.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewPool(2); Stop()
Output: returns promptly
```

**Example 2:**

```
Input:  NewPool(3); 30 jobs; Stop()
Output: all 30 ran, Stop returns
```

**Example 3:**

```
Input:  NewPool(1); one job; Stop()
Output: the job ran, Stop returns
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Receiving from a closed channel** | It succeeds immediately with the zero value, forever — here, a nil `func()`. |
| 2 | **`for range ch`** | Ranging over a channel ends when it closes; that is the loop's termination condition. |
| 3 | **`v, ok := <-ch`** | The two-value form is the explicit alternative; the single-value form throws the signal away. |

## Hint

What does `<-p.jobs` give a worker after the channel is closed?

## Validate

```bash
make verify
```
