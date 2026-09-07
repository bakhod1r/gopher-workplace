# Sibling Cancel

**Level:** staff
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A query fans out to every shard, and the operation's result is decided by the first failure: once one shard cannot answer, the response is an error whatever the others come back with. From that instant the siblings' work is worthless — and they are holding connections and CPU that the retry, already on its way, is about to need.

The code in [siblingcancel.go](siblingcancel.go) compiles, runs every shard and reports the first error. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RunAll` so that:

1. All shards succeeding returns `nil`.
2. The first error is what `RunAll` returns.
3. That first error stops every sibling promptly, with their contexts ending.
4. The caller's own cancellation still reaches the shards.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
8 shards, all succeed        => nil
```

**Example 2:**

```
shard 2 fails               => that error, others stopped
```

**Example 3:**

```
caller cancels              => context.Canceled from the shards
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Derive to control** | You can only cancel a context you created; handing the parent through leaves you no lever. |
| 2 | **Fail fast is a resource decision** | Sibling work after the first failure is load the retry has to compete with. |
| 3 | **Cancel once, under the lock** | The first recorded error is the one that cancels — the same test that decides the result. |
| 4 | **`defer cancel()`** | Releases the derived context on every path, including the all-succeeded one. |

## Hint

The workers run with the caller's context. Which context would `RunAll` have to hold in order to end them itself?

## Validate

```bash
make verify
go test -race ./...
```
