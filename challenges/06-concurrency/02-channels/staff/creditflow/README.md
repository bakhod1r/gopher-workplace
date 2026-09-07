# Credit Flow

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

Calls into the shared database are limited by credits: one buffered channel slot per permitted concurrent call. The ceiling is not a performance tuning knob — the database has a hard connection limit, and exceeding it does not slow this service down, it makes the database refuse every service.

The code in [creditflow.go](creditflow.go) compiles, runs every call, and never deadlocks. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Do` so that:

1. Every call still runs, and `Wait` still returns once they are done.
2. At most `limit` calls are inside `work` at any moment.
3. With one credit, calls do not overlap at all.
4. 2_000 callers against 4 credits never breach the ceiling.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
l := New(4); 2_000 callers  => never more than 4 inside work
```

**Example 2:**

```
l := New(1); 500 callers    => strictly serialised
```

**Example 3:**

```
l := New(2); l.Do(f) x5     => f runs 5 times
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Channel as semaphore** | Capacity *is* the ceiling — but only if acquiring is a blocking send. |
| 2 | **`select` with `default`** | Turns "wait for a credit" into "carry on without one". |
| 3 | **Backpressure is the point** | Blocking the caller is the mechanism that protects the upstream. |
| 4 | **Symmetric release** | Every acquired credit is returned exactly once; a conditional acquire needs a conditional release, which is a smell. |

## Hint

Under a burst, which branch of the acquire `select` runs — and what has the caller acquired when it enters `work` through that branch?

## Validate

```bash
make verify
go test -race ./...
```
