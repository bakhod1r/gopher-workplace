# Lease Once

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Resolving the storage endpoint is expensive, so it happens once per process behind a `sync.OnceFunc` and every request reuses the answer. The standby endpoint exists for disaster recovery and is only ever selected when an operator forces a failover.

The code in [leaseonce.go](leaseonce.go) compiles, resolves exactly once under any amount of concurrency, and sends all production traffic to the disaster-recovery region. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `NewLease` so that:

1. The first call to `Endpoint` resolves to the **primary** endpoint.
2. Resolution happens exactly once, however many goroutines call `Endpoint`.
3. `Failover` still moves the lease to the standby endpoint afterwards.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
NewLease("eu-1", "eu-2").Endpoint()   => "eu-1"
```

**Example 2:**

```
l.Endpoint(); l.Endpoint(); l.Resolutions()   => 1
```

**Example 3:**

```
l.Failover(); l.Endpoint()   => "eu-2"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`sync.OnceFunc`** | Wraps a function so it runs at most once — it does not check *which* function. |
| 2 | **Method values** | `l.usePrimary` and `l.useFallback` share a type, so the compiler cannot help. |
| 3 | **Once is permanent** | A wrong one-shot initialisation has no second chance to correct itself. |
| 4 | **Correct concurrency, wrong behaviour** | No race, no double resolution, and every replica in the wrong region. |

## Hint

The `Once` machinery is flawless here. Read which function it was handed.

## Validate

```bash
make verify
go test -race ./...
```
