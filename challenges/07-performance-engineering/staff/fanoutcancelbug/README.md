# The Fan-Out That Kept Working After The Answer

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The shard scanner fans a lookup out over several workers and returns as soon as one of them finds the record. The lookups return the right answer and return it quickly, but the cluster's CPU graph shows every scan burning the full cost of a complete pass. There is a cancellation channel; it is closed at the right moment; nobody acts on it.

## Task

Fix the single planted bug in [fanoutcancelbug.go](fanoutcancelbug.go):

1. A worker must stop pulling items once the search has been decided.
2. The returned answer and the no-match case must not change.
3. With the answer at item 0 of 200000, the predicate must run at most 20000 times.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  FindFirst([1,2,3], 2, v == 2)
Output: 2, true
```

**Example 2:**

```
Input:  FindFirst([0..999], 4, v < 0)
Output: 0, false   (every item examined — there is no early answer)
```

**Example 3:**

```
Input:  FindFirst([0..199999], 4, v == 0); count of predicate calls
Output: far below 200000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancellation is cooperative** | Closing a done channel changes nothing until a receiver checks it and acts. |
| 2 | **Non-blocking select** | `select` with a `default` polls; what matters is what the ready case then does. |
| 3 | **Measuring wasted work** | Count predicate calls, not seconds — an operation counter is deterministic and CI-safe. |

## Hint

The worker loop already looks at the done channel. Ask what happens when it fires.

## Validate

```bash
make verify
```
