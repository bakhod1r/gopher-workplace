# Batch Partial

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The store has no transaction spanning records: a record that was written stays written, whatever happens to its neighbours. So a partly failed batch is an ordinary outcome, and the caller's job is to retry *exactly* the records that failed.

That makes the per-record outcome the product. Reporting the whole batch as failed sends the caller back to re-write records that are already stored — and the store is not idempotent, so those become duplicates.

The code in [batchpartial.go](batchpartial.go) compiles, writes every record concurrently under a worker limit, and keeps the outcomes in record order. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Apply` so that:

1. A batch that succeeds entirely reports no errors.
2. Only the records that actually failed carry errors.
3. Each failed record carries *its own* error, matchable with `errors.Is`.
4. A batch where every record fails still reports an error for each.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
records 2 and 5 fail  => exactly those two carry errors
```

**Example 2:**

```
all records succeed    => no errors
```

**Example 3:**

```
record 1 fails with A, record 7 with B  => each keeps its own cause
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Partial failure is the normal case** | Without a transaction, "the batch failed" is not a fact the store supports. |
| 2 | **Report per unit of work** | The caller's retry granularity is the record, so the outcome must be too. |
| 3 | **Do not overwrite results** | Each goroutine already wrote the truth; the summary step destroys it. |
| 4 | **Retry amplification** | Re-sending written records duplicates them in a non-idempotent store. |

## Hint

By the time `wg.Wait()` returns, every outcome is already correct. What happens to them next?

## Validate

```bash
make verify
go test -race ./...
```
