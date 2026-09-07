# Leader Lease

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The singleton job — compaction, the billing rollup, whatever must happen exactly once in the cluster — runs on whichever node holds the lease. The lease is granted for a fixed term and has to be renewed.

That term is the whole safety argument. When a renewal fails, the rest of the cluster considers the lease expired the moment its term runs out, and another node is entitled to take over. Anything this node does after that point is a *second leader* working on the same data.

The clock is injected so the behaviour can be driven exactly.

The code in [leaderlease.go](leaderlease.go) compiles, renews correctly and tracks the expiry. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Do` so that:

1. The job runs while the lease is valid.
2. A renewal extends the lease, and work continues.
3. Once the term has run out without a successful renewal, the job does not run.
4. A leader that renews again resumes work.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
lease valid           => the job runs, Do returns true
```

**Example 2:**

```
renewal fails, term elapses  => the job does not run, Do returns false
```

**Example 3:**

```
renewal succeeds afterwards  => the job runs again
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A lease is time-bounded** | Holding it once is not holding it now. |
| 2 | **Check at the point of use** | The renewal loop's success is stale by the time the job starts. |
| 3 | **Fencing** | Without an expiry check, a partitioned node keeps acting as leader. |
| 4 | **Fail closed** | An uncertain leader must stop working, not carry on. |

## Hint

`expires` is maintained carefully by `Renew`. Which code ever reads it?

## Validate

```bash
make verify
go test -race ./...
```
