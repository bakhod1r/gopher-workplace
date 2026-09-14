# Expiring Leader Lease

**Level:** middle  
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Only one node in the cluster may run the scheduled jobs, so the nodes compete for a lease. A plain "who set the flag first" lock would work right up to the first crash: the winner dies holding it and the cluster never runs a job again. So the lease carries an expiry. A leader keeps it by renewing before the ttl runs out; a leader that stops renewing loses it automatically, and someone else takes over.

The whole state — who holds it, and until when — is two fields that must be read and written together. Deciding "is it free?" and then writing "it is mine now" in two separate critical sections is how two nodes both become leader. One mutex, one critical section, both fields.

The clock is injected so time can be moved deliberately in a test rather than waited out.

## Task

Implement the exported function(s) in [leaderlease.go](leaderlease.go) so that:

1. `NewLease` stores the ttl and the clock; nobody holds a fresh lease.
2. `Acquire` grants the lease when it is free, expired, or already held by the same node, and refuses while another node's lease is live. Both the check and the grant happen under one lock.
3. `Renew` extends the lease by a full ttl **from now**, and only for the live holder — an expired holder must go back through `Acquire`.
4. `Release` clears the lease only if the caller is the current holder.
5. `Holder` reports a holder only while the lease is live.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  l.Acquire("a"); l.Acquire("b")
Output: true, then false   // a's lease is live
```

**Example 2:**

```
Input:  l.Acquire("a"); clock advances past the ttl; l.Acquire("b")
Output: true   // a crashed, the lease lapsed
```

**Example 3:**

```
Input:  64 nodes call Acquire at the same instant
Output: exactly one of them gets true
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Check and act in one critical section** | Releasing the lock between "is it free?" and "it's mine" is what elects two leaders. |
| 2 | **Related fields share a lock** | `holder` and `expiry` are one fact; nobody may observe half of it. |
| 3 | **Expiry as liveness** | A lock that cannot expire cannot survive the death of its holder. |
| 4 | **Ownership checks** | `Renew` and `Release` must verify who is calling, or a stale node cancels its successor. |
| 5 | **Injected clocks** | Time as a dependency makes expiry testable without sleeping. |

## Hint

`Acquire` is one lock acquisition, not two: read `holder` and `expiry`, decide, and write the new values before you unlock.

## Validate

```bash
make verify
go test -race ./...
```
