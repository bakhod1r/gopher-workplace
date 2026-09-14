# Sixteen Shards And Still One Lock's Worth Of Throughput

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The sample counter was sharded to take the contention off a single mutex. Throughput did not move. The mutex profile shows almost all the wait time sitting on two of the sixteen shard locks, and the rest of the shards are empty. The keys are not being spread by their contents.

## Task

Fix the single planted bug in [stripedhashbug.go](stripedhashbug.go):

1. Find and fix the one bug so keys spread over every stripe.
2. A key must keep mapping to the same stripe on every call — reads and writes have to meet on one shard lock.
3. The returned stripe must stay in range for any key, and concurrent writers must remain race-free.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  New(8); Add("main;work", 3); Add("main;work", 4); Get("main;work")
Output: 7
```

**Example 2:**

```
Input:  New(8); Get("absent")
Output: 0
```

**Example 3:**

```
Input:  New(8); Add 4096 distinct keys; StripeLen(i) for each i
Output: every stripe non-empty, none holding more than a quarter of the keys
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Sharding needs a spreading function** | A stripe index is only useful if it depends on the whole key, not on one cheap property of it. |
| 2 | **Lock and bucket must agree** | The stripe decides which mutex guards the entry; reader and writer must compute it identically. |
| 3 | **Contention is a distribution problem** | N locks give N-way concurrency only when the load lands on all N. |

## Hint

Two keys of the same length are not the same key.

## Validate

```bash
make verify
```
