# Warehouse Stock Reservation

**Level:** middle
**Topic:** 06-concurrency → 02-channels

## Context

Checkout reserves stock for every SKU in a basket. Each reservation is a slow warehouse round trip, so the service runs a fixed pool of workers over a job channel instead of one goroutine per SKU. The response body still lists quantities in basket order, so the pool must not shuffle the results.

## Task

Implement the stubbed function in [inventoryreserve.go](inventoryreserve.go) so that:

1. Every SKU is reserved exactly once.
2. The returned quantities line up with `skus` positionally, whatever order the workers finish in.
3. At most `workers` reservations run at the same time; `workers` of zero or less means one.
4. An empty `skus` slice returns `nil` without starting any goroutine.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  skus: A,BB,CCC workers 2, reserve = len(sku)
Output: [1 2 3]
```

**Example 2:**

```
Input:  skus: AA,B workers 0, reserve = len(sku)
Output: [2 1]
```

**Example 3:**

```
Input:  skus: (none) workers 3
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Job channel as a queue | Workers `range` over one unbuffered channel; the channel hands each index to exactly one worker. |
| 2 | Close ownership | The dispatcher owns `jobs` and closes it after the last index, which ends every worker's `range`. |
| 3 | Order without a lock | Sending indices, not values, lets each worker write to its own slot in a pre-sized slice — distinct elements, no data race. |
| 4 | `sync.WaitGroup` | Wait for all workers before reading the result, otherwise you read half-filled slots. |

## Hint

Send indices over `jobs`, not SKUs. A pre-sized `[]int` plus one writer per index needs no mutex; `wg.Wait()` is the happens-before edge that makes the writes visible.

## Validate

```bash
make verify
```
