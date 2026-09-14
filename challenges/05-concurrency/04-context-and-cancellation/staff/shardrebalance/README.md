# Shard Rebalance

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The coordinator holds one lease per shard. Each lease owns a cancellable context and a monitor goroutine that exits when the lease is cancelled. Rebalancing reassigns a shard — thousands of times a day in a busy cluster — and the previous owner's lease has to be retired when it does.

The code in [shardrebalance.go](shardrebalance.go) compiles, assigns and releases correctly, and reports the right shard map at every point. The process still grows a goroutine per rebalance until it dies. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Assign` so that:

1. Replacing an assignment retires the lease it replaced.
2. `Live()` equals the number of shards currently held, whatever the rebalance history.
3. After 10_000 rebalances of one shard under a never-cancelled parent, releasing the shard brings the goroutine count back to its baseline.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
c.Assign(ctx, "shard-1"); c.Live()                          => 1
```

**Example 2:**

```
c.Assign(ctx, "s1"); c.Assign(ctx, "s1"); c.Live(), c.Retired()   => 1, 1
```

**Example 3:**

```
10_000 rebalances, then Release   => Live() == 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A `CancelFunc` is an obligation** | Overwriting the variable that holds it does not run it; the context stays alive forever. |
| 2 | **Dropped cancels are unrecoverable** | Once the last reference is gone, nothing can ever cancel that subtree. |
| 3 | **Parent lifetime decides the blast radius** | Under `context.Background()` the leaked leases live until the process exits. |
| 4 | **Bounded goroutine ceiling** | The fix is verified by the goroutine count returning to baseline, not by the map looking tidy. |

## Hint

Read the three lines that swap the map entry, and ask what happens to the value that was there.

## Validate

```bash
make verify
go test -race ./...
```
