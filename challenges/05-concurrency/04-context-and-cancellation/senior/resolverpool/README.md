# One Deadline Released, the Rest Leaked

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A config reload resolves every upstream hostname before swapping the routing table — thousands of lookups in one pass, each with its own short deadline. Heap profiles after a reload show tens of thousands of live `context.timerCtx` values that only disappear minutes later, as their deadlines fire one by one.

The code in [resolverpool.go](resolverpool.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ResolveHosts` so that:

1. Every lookup runs with its own `perLookup` deadline.
2. Each lookup's context is released as soon as that lookup returns, not at function exit.
3. Addresses are returned in host order; a failed lookup returns what has been resolved so far plus the error.
4. An empty host list resolves nothing and returns no error.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  ResolveHosts(ctx, 3 hosts, time.Second, ok resolver)
Output: 3 addresses, nil
```

**Example 2:**

```
Input:  ResolveHosts(ctx, nil, time.Second, ok resolver)
Output: no addresses, nil
```

**Example 3:**

```
Input:  ResolveHosts(ctx, 4 hosts, time.Second, third host missing)
Output: 2 addresses, errNXDomain
```

_Explanation:_ the resolved prefix is still returned.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **One cancel per context** | Every `WithTimeout` hands back its own cancel, and only calling it frees the context. |
| 2 | **Releasing inside the loop** | Per-iteration resources are released per iteration, right after the call. |
| 3 | **Timer lifetime** | An unreleased timeout context stays registered on its parent until the deadline fires. |

## Hint

Every lookup's cancel func is carefully kept. Find the line that calls one.

## Validate

```bash
make verify
go test -race ./...
```
