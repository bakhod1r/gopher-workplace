# Cause Chain

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Every supervised job records why it stopped. During a rolling deploy the supervisor sweeps the whole fleet with `Shutdown`, including jobs that had already died of their own causes moments earlier. The incident report is built from these reasons, so a job killed by a quota breach must still say "quota breach" after the sweep — otherwise every incident looks like a deploy.

The code in [causechain.go](causechain.go) compiles and reports the right reason for any job that ends exactly once. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Cause` so that:

1. A live job reports a nil cause.
2. A job that ended reports the **first** reason recorded, not the most recent.
3. `Err()` still reports `context.Canceled` once the job has ended.
4. Sweeping 100_000 jobs preserves every job's own cause and leaves the goroutine count bounded.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
j.Fail(errQuota); j.Cause()                => errQuota
```

**Example 2:**

```
j.Fail(errQuota); j.Shutdown(); j.Cause()  => errQuota
```

**Example 3:**

```
j.Shutdown(); j.Cause()                    => ErrShutdown
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.Cause`** | Reports the reason of the *first* cancellation; later calls to the cancel func are no-ops. |
| 2 | **First cause wins** | That is the semantic you want: the first cancellation is the one that stopped the work. |
| 3 | **Shadow state drifts** | A hand-kept "most recent reason" field silently overrides the context's own answer. |
| 4 | **Sweeps are second cancels** | Fleet-wide shutdown cancels everything again — including what already died. |

## Hint

`Fail` and `Shutdown` both update a debug field *and* cancel. Which of the two does `Cause` consult, and which one does the context believe?

## Validate

```bash
make verify
go test -race ./...
```
