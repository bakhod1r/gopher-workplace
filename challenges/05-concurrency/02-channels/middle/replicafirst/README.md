# Fastest Replica Read

**Level:** middle
**Topic:** 05-concurrency → 02-channels

## Context

A read is dispatched to every replica at once and the first answer back is served — a hedged read. Replicas that lose the race are simply abandoned, but abandoning them must not park a goroutine on an unbuffered channel for the life of the process. If every replica gives up without answering, the caller needs to know.

## Task

Implement the stubbed function in [replicafirst.go](replicafirst.go) so that:

1. The first answer produced by any replica is returned with `true`.
2. Slow or silent replicas never delay the result.
3. `"" , false` comes back only when every replica closed without answering, or there were no replicas.
4. Losing replicas must not leave a goroutine blocked forever on a send.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  replicas [closed], [r2], [closed]
Output: "r2", true
```

**Example 2:**

```
Input:  replicas [closed], [closed]
Output: "", false
```

**Example 3:**

```
Input:  replicas (none)
Output: "", false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Fan-in for a race | `select` cannot take a *slice* of channels; one forwarder goroutine per channel into one collector can. |
| 2 | Capacity as a leak fix | Buffering the collector to `len(replicas)` means every forwarder can deposit and exit even though only one reply is read. |
| 3 | Close means "nobody won" | A `wg.Wait()`-then-`close` goroutine turns "all replicas silent" into a closed collector, which the comma-ok receive reads as `false`. |
| 4 | Comma-ok as the verdict | One receive answers both questions: what the reply was, and whether there was one. |

## Hint

Forward each replica's first value into `replies := make(chan string, len(replicas))`. A closer goroutine does `wg.Wait()` then `close(replies)`. The result is a single comma-ok receive.

## Validate

```bash
make verify
```
