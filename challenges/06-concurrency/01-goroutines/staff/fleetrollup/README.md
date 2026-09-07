# Fleet Rollup

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The capacity report sums CPU seconds across the fleet: one worker per slice of hosts, each writing its own subtotal, and a final pass that adds the subtotals up. The report is always plausible and always slightly wrong — and the smaller the fleet, the more often it happens to be right.

The code in [fleetrollup.go](fleetrollup.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RollUpFleet` so that:

1. The total equals the sum of every host's CPU seconds.
2. It holds for a 200,000-host fleet with 2, 8 and 32 workers — the graded constraint.
3. `go test -race` reports no data race between the workers' writes and the rollup's reads.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
RollUpFleet([]string{"a", "bb"}, 1, cpu) => 3, [3]
```

**Example 2:**

```
RollUpFleet(nil, 4, cpu)                 => 0, []
```

**Example 3:**

```
RollUpFleet(hosts, 0, cpu)               => 0, []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Wait` is the happens-before edge** | Reading what a goroutine wrote is only defined *after* an edge orders the write before the read. `Done` → `Wait` is that edge. |
| 2 | **Statement order is not execution order** | Placing the read before `Wait` does not make it "a bit early"; it makes it undefined. |
| 3 | **Zero values look like data** | An unwritten `int64` subtotal reads as 0, so the report is quietly low instead of obviously broken. |
| 4 | **Distinct indices need no lock** | The workers' writes to `subtotals[p]` are already safe; the only defect is *when* the caller reads them. |

## Hint

Ask what has been written into `subtotals` at the instant the summing loop runs.

## Validate

```bash
make verify
go test -race ./...
```
