# The Spin Wait That Never Yields

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The readiness gate in the request path was written as a spin wait because the flag is usually already set and a channel receive cost too much on the hot path. On a large machine nobody noticed. On the single-core container the service now ships in, one request thread pins the CPU at 100% and the goroutine that would open the gate does not get scheduled until the runtime forcibly preempts the spinner. The gate keeps a spin counter for exactly this reason.

## Task

Fix the single planted bug in [spinbackoffbug.go](spinbackoffbug.go):

1. Make the wait loop give the processor back so the opener goroutine can run.
2. `Await` must still return the number of spins it burned, and still return 0 when the gate is already open.
3. The recorded spin budget must stay small even when there is only one processor.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  g := NewGate(); g.Open(); g.Await()
Output: 0
```

**Example 2:**

```
Input:  GOMAXPROCS(1); one goroutine in Await, another calling Open
Output: Await returns after at most a few thousand spins
```

**Example 3:**

```
Input:  8 waiters and one opener on a single processor
Output: every waiter returns, and g.Spins() stays under 5000 per waiter
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Spin waiting** | A tight loop over an atomic load makes no progress for anyone else on that processor. |
| 2 | **`runtime.Gosched`** | Yielding hands the P back to the scheduler so a runnable goroutine can be picked up immediately. |
| 3 | **Async preemption is a backstop, not a design** | The runtime will eventually preempt a spinner, but "eventually" is milliseconds of a burned core. |

## Hint

The loop already counts its spins and there is already a helper that knows what to do with that count.

## Validate

```bash
make verify
```
