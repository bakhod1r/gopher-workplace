# The Head Start Slot

**Level:** junior  
**Topic:** 13-runtime-and-internals

## Context

Each P in the Go scheduler keeps a local run queue, and in front of that queue sits a single `runnext` slot. When a goroutine is readied — unblocked by a channel send, a mutex release, a timer — it lands in that slot instead of the back of the queue, so the goroutine that was just woken runs next rather than after everything already waiting. The slot holds exactly one goroutine: readying another evicts the current occupant to the back of the FIFO queue.

You are modelling that structure. No `runtime` calls, no goroutines — just the data structure and its ordering rule.

## Task

Implement `Ready`, `Run` and `Len` in [runnextslot.go](runnextslot.go):

1. `Ready(g)` puts `g` in `runnext`; any goroutine already there moves to the back of the FIFO queue.
2. `Run()` takes `runnext` if it is occupied, otherwise the front of the queue, removing it either way. It reports `"", false` when nothing is runnable.
3. `Len()` counts everything runnable, `runnext` included.

## Examples

**Example 1:**

```
Input:  Ready("g1"); Ready("g2"); Run()
Output: "g2", true
```

**Example 2:**

```
Input:  Ready("g1"); Ready("g2"); Ready("g3"); drain
Output: [g3 g1 g2]
```

**Example 3:**

```
Input:  Run() on an empty P
Output: "", false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The runnext slot** | Its whole purpose is latency: the just-readied goroutine skips the queue. |
| 2 | **Eviction, not replacement** | The displaced goroutine stays runnable — it goes to the back, it is not dropped. |
| 3 | **FIFO behind the slot** | Once the slot is spent, the queue drains in the order goroutines were evicted into it. |
| 4 | **Clearing the slot** | Running the slot's goroutine must empty it, or the same one runs forever. |

## Topics used again

Methods on pointer receivers, slices as queues, multiple return values with the ok idiom, the zero value as the empty case.

## Hint

Three fields' worth of state fits in two: a `string` that is `""` when the slot is free, and a slice you append to and reslice from the front.

## Validate

```bash
make verify
```
