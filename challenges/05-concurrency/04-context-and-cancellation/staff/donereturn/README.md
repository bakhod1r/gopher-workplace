# Done Return

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Each worker in the pool drains jobs until the stream closes or the context ends. Cancellation has two halves: stop taking new work, *and* give the pool slot back. A worker that does only the first half never finishes — the shutdown waits for a drain that cannot happen, and the pool's capacity quietly disappears one worker at a time.

The code in [donereturn.go](donereturn.go) compiles and drains a stream to completion correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Worker` so that:

1. A worker drains a closed stream and returns the number of jobs it processed.
2. A cancelled worker returns promptly, even with work still queued.
3. The returned count matches the jobs actually applied.
4. A pool of 200 workers on an endless stream all return when the shutdown starts.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
stream of 3 jobs, then closed  => 3
```

**Example 2:**

```
cancelled context, 10 jobs queued  => returns promptly
```

**Example 3:**

```
200 workers, cancel()          => every worker returns
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A closed `Done` stays ready** | Selecting on it repeatedly spins; it never blocks again. |
| 2 | **Noticing is not stopping** | The cancellation arm has to actually leave the loop. |
| 3 | **Two closing conditions** | Stream closed and context done are separate exits; both must return. |
| 4 | **A hung worker is a lost slot** | Nothing errors — the pool just shrinks. |

## Hint

The context is cancelled and the loop goes round again. Which arm is ready now, and what does the body of that arm do?

## Validate

```bash
make verify
go test -race ./...
```
