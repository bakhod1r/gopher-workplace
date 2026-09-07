# Background Leak

## Intuition

Contexts form a tree, and cancellation travels down its edges. `context.WithTimeout(parent, d)` creates a child that is cancelled by *either* the timeout or the parent — that "either" is the entire mechanism.

Deriving from `context.Background()` creates a root instead: a context with no parent and therefore nothing to propagate into it. The per-shard timeout still works, which is why the timeout test passes, and the request's cancellation now reaches nobody. `Fanout` blocks in `wg.Wait()` until the last per-shard timer fires — an hour, in the test — with every worker holding a connection for a result that will be discarded.

Detaching from the request is occasionally what you want (a fire-and-forget audit write that must survive the response). That intent has its own spelling: `context.WithoutCancel(ctx)`, which keeps the values and drops the cancellation. Reaching for `Background` inside a request handler is almost always the accident it is here.

## Approach

1. Derive the per-shard context from the request context.
2. Keep the per-shard timeout — it composes, shortening the effective deadline.
3. Keep `defer cancel()` so the timer is released as soon as the shard is done.

## Solution

```go
shardCtx, cancel := context.WithTimeout(ctx, perShard)
```

## Walkthrough

- `TestFanoutRunsEveryShard` and `TestPerShardTimeoutStillApplies` both pass with the bug — the detached context still carries the shard's own deadline.
- `TestRequestCancellationReachesEveryShard` is the discriminator: it waits until all 64 workers are inside `work`, cancels, and bounds the wait so a hung `Fanout` is reported instead of hanging the suite. `perShard` is an hour so nothing but the request can stop them.
- `TestDeadlineOfTheRequestBoundsTheShards` restates the rule as a deadline rather than an explicit cancel, catching a "fix" that only wires up `Done` for manual cancellation.
- The goroutine settle proves the workers actually exited rather than being left parked.
- `defer cancel()` stays outside the markers because it is already right; without it every shard would leak its timer until it fired.

## Pitfalls

- `context.Background()` (or `TODO()`) inside request-scoped code — the defect here.
- Passing the parent through but forgetting `cancel()`: the timer and the child's registration on the parent stay alive until the deadline.
- Using `context.WithoutCancel` when you did mean to inherit cancellation: correct API, wrong intent.
- Expecting a longer child timeout to extend the parent's deadline — the effective deadline is always the earliest one in the chain.
