# Push Fan-Out Goroutine Budget

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

A broadcast notification goes to the entire install base — millions of device tokens. The gateway caps concurrent connections, so the sender uses a buffered channel as a counting semaphore. The limit exists for two reasons: to respect the gateway, and to stop the sender allocating a goroutine stack for every token in the list.

The code in [pushspawn.go](pushspawn.go) compiles, honours the gateway limit exactly, and still falls over on a large broadcast. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `FanOutPush` so that:

1. At most `limit` pushes are in flight (a value below 1 means 1).
2. At most `limit` push goroutines *exist* at any moment — the token list must never be turned into a goroutine per token.
3. The count of accepted tokens is returned; a rejected token is skipped, not fatal.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
FanOutPush(["a" "b" "c"], 2, push) => 3
```

**Example 2:**

```
FanOutPush(["a" "gone-b"], 2, push) => 1
```

**Example 3:**

```
FanOutPush(nil, 2, push) => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Where the acquire happens** | Acquiring inside the goroutine bounds *work*; acquiring before `go` also bounds *goroutines*. |
| 2 | **Back-pressure on the spawner** | A full semaphore should block the loop that creates goroutines — that is the whole mechanism. |
| 3 | **Cost of a goroutine** | Small, but not free: a stack plus every variable it captured, times the length of the input. |
| 4 | **Correct yet unscalable** | The limit is honoured and the result is right; only the goroutine count betrays the defect. |

## Hint

Move one line across the `go` keyword.

## Validate

```bash
make verify
go test -race ./...
```
