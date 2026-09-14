# Leader Lease

## Intuition

A lease is a *time-bounded* claim, and the planted `Do` treats it as a permanent one: this node was elected once, so it acts as leader forever. The expiry is tracked correctly by `Renew` and never consulted.

The failure needs no bug anywhere else in the system. The node is partitioned, its renewals fail, the rest of the cluster waits out the term and elects a new leader — which is the *correct* behaviour on their side. Meanwhile this node keeps compacting, and two leaders are now writing the same data. Split-brain is not caused by the cluster losing track of who is leader; it is caused by the old leader not noticing.

The rule is to check at the point of use, not at the point of election, and to fail closed: an uncertain leader stops.

## Approach

1. Compare the current time against `expires`.
2. If the lease has run out, do nothing and report `false`.
3. Otherwise run the job.

## Solution

```go
// The lease is only valid until it expires: past that the cluster has
// already given it to somebody else.
if !l.Now().Before(l.expires) {
	return false
}

job()
return true
```

## Walkthrough

- `TestLeaderRunsWhileTheLeaseHolds` and `TestRenewalExtendsTheLease` pass with the bug: while the lease is valid, "always run" and "run if valid" agree.
- `TestExpiredLeaseStopsTheJob` is the discriminator — a failed renewal plus enough elapsed time — and names the consequence: two leaders compacting the same data.
- `TestBoundaryIsTheExpiry` pins the moment: valid one second before, invalid after, so a fix with the comparison inverted or off by a term fails.
- `TestRecoveredLeaseResumesWork` keeps a recovered leader useful; failing closed must not be permanent.
- The injected clock makes all of this exact rather than timing-dependent, and reading `Now()` under the same lock that `Renew` takes keeps the check and the renewal from interleaving.

## Pitfalls

- Treating election as a permanent state — the defect here.
- Checking the lease before starting a long job but not during it: for work measured in minutes, the check belongs on each unit of work.
- Trusting local time exactly at the boundary: real implementations renew well before the expiry and treat the last fraction of the term as already lost.
- Failing open ("carry on until we know otherwise"): that is the split-brain, stated as a policy.
