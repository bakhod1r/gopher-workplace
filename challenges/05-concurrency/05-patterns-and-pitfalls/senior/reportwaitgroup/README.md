# Report Section Builder

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The reporting service renders each section of a report — intro, sales, churn, appendix — concurrently, then stitches them together in report order. Sections are independent, so one goroutine per section writing into its own slot is the right shape.

The code in [reportwaitgroup.go](reportwaitgroup.go) compiles and passes on two-section reports, and on a real report it comes back with most sections blank. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `BuildReport` so that:

1. `BuildReport` returns only after every section has been rendered.
2. The sections come back in report order, one slot per section.
3. The caller never reads the slice while a renderer is still writing to it — the run must be clean under `go test -race`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
BuildReport(["intro" "sales"], render) => ["html:intro" "html:sales"]
```

**Example 2:**

```
BuildReport(["solo"], render) => ["html:solo"]
```

**Example 3:**

```
BuildReport(nil, render) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`wg.Wait` as a join** | Launching work is not the same as completing it; something has to join the goroutines back. |
| 2 | **Happens-before** | `Wait` returning after the last `Done` is what makes the renderers' writes visible to the caller. |
| 3 | **Zero values as evidence** | An unfinished slot holds `""`, so the defect looks like missing data rather than a crash. |
| 4 | **Read/write race** | Returning early hands the caller a slice that goroutines are still writing — a race, not just a timing bug. |

## Hint

`wg.Add` and `wg.Done` are both there. Count the third member of that family.

## Validate

```bash
make verify
go test -race ./...
```
