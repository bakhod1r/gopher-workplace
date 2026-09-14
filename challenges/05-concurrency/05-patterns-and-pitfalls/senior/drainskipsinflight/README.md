# Graceful Queue Drain

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Before a deploy the orchestrator closes a shutdown channel and expects the job pool to stop *gracefully*. The queue is filled up front, so anything in it has already been handed out; the feeder records what it never enqueued as `Skipped`, and an operator re-queues that list after the deploy.

The code in [drainskipsinflight.go](drainskipsinflight.go) compiles and stops promptly on shutdown, and it loses jobs: they appear in neither list, so nobody ever re-runs them. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `DrainQueue` so that:

1. Shutdown stops the *feeder*; jobs it never enqueued go to `Skipped`.
2. A job that reached the queue is always handled and always appears in `Done`.
3. Every input job appears exactly once across the two slices, which stay sorted.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
DrainQueue(open shutdown, ["a" "b"], 2, handle) => {Done:["ok:a" "ok:b"] Skipped:[]}
```

**Example 2:**

```
DrainQueue(closed shutdown, ["a" "b" "c"], 3, handle) => {Done:[] Skipped:["a" "b" "c"]}
```

**Example 3:**

```
DrainQueue(open shutdown, nil, 2, handle) => {Done:[] Skipped:[]}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Graceful vs abrupt** | Graceful shutdown stops *intake*; the workers keep going until the queue is empty. |
| 2 | **Where the signal belongs** | One place — the producer. A shutdown check in the consumer discards accepted work. |
| 3 | **Accounting invariants** | "Every job in exactly one list" is the property an operator actually depends on. |
| 4 | **Silent loss** | No error, no panic: the job simply stops existing, and only reconciliation finds it. |

## Hint

The feeder already refuses new work on shutdown. What does the second check add, and what does it cost?

## Validate

```bash
make verify
go test -race ./...
```
