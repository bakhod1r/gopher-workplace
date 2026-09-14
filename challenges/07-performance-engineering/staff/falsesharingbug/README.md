# The Counters That All Pointed At One Cell

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The ingest pipeline keeps one padded counter per worker so the hot path needs neither a lock nor an atomic: each worker writes only its own cache line, and the totals are summed after the run. The padding is there, the workers are there, and the reported throughput is roughly one worker's worth no matter how many workers are configured.

## Task

Fix the single planted bug in [falsesharingbug.go](falsesharingbug.go):

1. `Add` must credit the calling worker's own cell.
2. `PerWorker` must show each worker's own tally.
3. Eight workers doing 200000 increments each must total exactly 1600000, and the fixed code must be clean under `-race`.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  c := New(2); c.Add(0, 3); c.Add(1, 4); c.Total()
Output: 7
```

**Example 2:**

```
Input:  c := New(4); c.Add(2, 7); c.PerWorker()
Output: [0 0 7 0]
```

**Example 3:**

```
Input:  8 goroutines, worker w calling c.Add(w, 1) 200000 times; c.Total()
Output: 1600000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Sharding removes synchronisation** | A lock-free counter is only safe while each writer truly has its own slot. |
| 2 | **Read-modify-write is not atomic** | `x += 1` is a load, an add and a store; two goroutines interleaving them lose updates. |
| 3 | **Cache-line padding** | Padding buys you speed, not correctness — it does nothing if everyone writes the same cell. |

## Hint

Compare the index `Add` writes to with the argument it was given.

## Validate

```bash
make verify
```
