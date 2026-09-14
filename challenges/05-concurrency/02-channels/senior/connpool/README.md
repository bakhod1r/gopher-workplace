# Database Connection Pool

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

Reporting queries run in parallel, but the database has a hard connection budget shared with the rest of the platform. The report runner therefore holds a pool: a query may only start once it has taken a connection slot, and it returns the slot when it finishes.

A large report opens one connection per query and trips the database's limit.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [connpool.go](connpool.go) so that:

1. Every query runs exactly once and results come back in query order.
2. At most `limit` queries are in flight at any moment.
3. A `limit` of zero or less means one connection.
4. An empty query list returns `nil`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  queries q1,q2,q3 limit 2
Output: [Q1 Q2 Q3], with never more than 2 connections open
```

**Example 2:**

```
Input:  queries q1 limit 4
Output: [Q1]
```

**Example 3:**

```
Input:  no queries
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Semaphore capacity is the limit | The number passed to `make` is the only thing enforcing the pool; everything else is bookkeeping. |
| 2 | Acquire before `go` | Taking the slot in the loop bounds goroutines as well as connections — but only if the buffer is small. |
| 3 | Sizing by the workload | A buffer as large as the query list can never fill, so the acquire never blocks and the pool is decorative. |
| 4 | Silent overload | Nothing fails locally; the damage lands on the shared database. |

## Hint

Under what circumstances can `connections <- struct{}{}` ever block, given how the channel is made?

## Validate

```bash
make verify
```
