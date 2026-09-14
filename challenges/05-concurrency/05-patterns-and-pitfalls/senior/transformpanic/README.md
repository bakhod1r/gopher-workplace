# Third-Party Transform Pipeline

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The ETL pipeline runs customer-supplied transforms over every record. Customer code panics — a nil map, an index out of range, a bad type assertion — and one bad transform must not take the worker process down. It must also not vanish: the customer needs to see which record failed and why.

The code in [transformpanic.go](transformpanic.go) compiles, survives panics, and reports nothing about them. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `TransformAll` so that:

1. A panic inside `transform` is recovered and recorded as that record's `Err`, mentioning that the transform panicked.
2. The failing record's `Record` field is still filled in, and `Out` stays empty.
3. Neighbouring records are unaffected, and the outcomes stay in input order.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
TransformAll(["a"], 2, up) => [{a A <nil>}]
```

**Example 2:**

```
TransformAll(["boom-1"], 2, up) => [{boom-1 "" transform panicked: …}]
```

**Example 3:**

```
TransformAll(nil, 2, up) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`recover` returns a value** | Discarding it turns a crash into a silent zero value — usually the worse outcome. |
| 2 | **Recover per goroutine** | A parent cannot recover a child's panic; the `defer` must live in the goroutine that panics. |
| 3 | **Panic as data** | `fmt.Errorf("%v panicked: %v", record, r)` puts the incident in the result instead of in a log nobody reads. |
| 4 | **Partial assignment** | The panic happens mid-statement, so the outcome slot is never written — the handler must write it. |

## Hint

`_ = recover()` catches the panic. What does it do with the evidence?

## Validate

```bash
make verify
go test -race ./...
```
