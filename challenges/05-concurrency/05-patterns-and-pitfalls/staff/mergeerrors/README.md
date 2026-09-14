# Merge Errors

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

A fan-out failure is rarely a single failure. A bad deploy fails every shard, a quota breach fails a subset, one flaky node fails exactly one — and the on-call engineer has to tell those apart from the error alone. The alert router matches on error identity, so a failure that does not survive into the returned error is an alert that never fires.

The code in [mergeerrors.go](mergeerrors.go) compiles, runs every shard concurrently and reports an error when something fails. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RunAll` so that:

1. All shards succeeding returns `nil`.
2. A single failure is reported and still matches with `errors.Is`.
3. Several different failures at once all survive — each one matches.
4. With every shard failing, the message names the individual shards, and the result unwraps to the list of errors.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
all shards succeed          => nil
```

**Example 2:**

```
shard 5 quota, shard 17 timeout  => errors.Is matches both
```

**Example 3:**

```
every shard fails            => the message names each shard
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`errors.Join`** | Combines several errors into one that `errors.Is` matches against all of them. |
| 2 | **Nil entries are skipped** | `Join` ignores nils and returns nil when everything is nil — no filtering needed. |
| 3 | **`Unwrap() []error`** | The joined error exposes its parts, so callers can inspect them individually. |
| 4 | **Losing failures loses alerts** | Keeping one error is a decision to discard evidence from an incident. |

## Hint

Two shards fail with different causes. How many of them can the returned value match?

## Validate

```bash
make verify
go test -race ./...
```
