# Result Buffer

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The shards are replicas, so any one of them can answer — which is why the request is sent to all of them and the first answer wins. The slower probes are abandoned deliberately: nobody will ever read their answers.

Abandoned is not the same as free. Those goroutines still have to finish and exit, because this runs on *every* request: one goroutine left parked per request is a leak measured in thousands per minute.

The code in [resultbuffer.go](resultbuffer.go) compiles and returns the fastest answer. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `First` so that:

1. The first answer to arrive is returned, errors included.
2. Every losing probe finishes and its goroutine exits.
3. 2_000 requests × 8 shards leave no goroutines behind.
4. The winning answer is still the fastest one.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
8 shards, shard 2 is fastest  => shard 2's answer
```

**Example 2:**

```
the only shard fails          => that error
```

**Example 3:**

```
2_000 requests                 => no goroutine growth
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Unbuffered send needs a receiver** | The losers have none, so they park forever. |
| 2 | **One slot per sender** | Capacity `n` guarantees every sender can deposit and exit. |
| 3 | **Abandoned work still costs** | Cancelling the read does not cancel the writers. |
| 4 | **Per-request leaks compound** | A leak per request is a leak per second times the request rate. |

## Hint

Seven probes finish after the winner. Where does each of them try to put its answer, and who is listening?

## Validate

```bash
make verify
go test -race ./...
```
