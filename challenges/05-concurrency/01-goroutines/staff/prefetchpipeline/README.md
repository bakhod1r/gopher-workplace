# Prefetch Pipeline

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The export job reads records in pages and hands each page to a pool of consumer
goroutines that weigh it. Pages are the unit of ownership: once a page goes into
the channel it belongs to whichever consumer picks it up, and the producer must
not touch it again.

The code in [prefetchpipeline.go](prefetchpipeline.go) compiles, keeps the
worker count it was told to, and produces plausible totals. Exactly one defect
is planted, between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RunPrefetch` so that:

1. The total is the sum over every record, exactly once, whatever the page size.
2. A short final page is still weighed.
3. 200,000 records across 2, 8 and 32 consumers give the same total every run.
4. `go test -race` is clean.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function
signature or the tests.

## Examples

**Example 1:**

```
RunPrefetch([]string{"a", "bb"}, 1, 2, weigh)  => weight of both records
```

**Example 2:**

```
10 records, pageSize 4                          => 3 pages: 4, 4, 2
```

**Example 3:**

```
RunPrefetch(records, 0, 4, weigh)               => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Slices share a backing array** | `page[:0]` keeps the same memory; only the length is reset. |
| 2 | **A channel send transfers ownership** | Whatever went through the channel is the receiver's now, including its backing array. |
| 3 | **Data race vs wrong answer** | The corrupted total is the symptom; the race is the defect, and `-race` names it. |
| 4 | **Capacity is not a copy** | `make(..., 0, pageSize)` inside the loop is what actually hands over fresh memory. |

## Hint

After the send, the producer keeps writing. Where do those writes land?

## Validate

```bash
make verify
go test -race ./...
```
