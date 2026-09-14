# Merge Drain

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

Events arrive from two independent regions and are merged into a single stream for the consumer. The regions are not synchronised: the secondary often keeps producing for minutes after the primary has drained and closed. Every event from both sources must reach the consumer, and the merged stream closes only when both sources are done.

The code in [mergedrain.go](mergedrain.go) compiles and merges both streams. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Merge` so that:

1. Every event from both sources reaches the consumer.
2. A source that closes early does not end the merge — the other keeps flowing.
3. The merged stream closes exactly when both sources have closed.
4. 200 rounds of 1_000 events leak no goroutines.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Merge(closed(1,2), closed(3))    => 1,2,3 in some order, then close
```

**Example 2:**

```
Merge(closed(), closed(4,5))     => 4,5, then close
```

**Example 3:**

```
Merge(closed(1), slow(0..49999)) => all 50_000 tail events still delivered
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Receiving from a closed channel** | Always ready, always yields the zero value — it never blocks again. |
| 2 | **Nil channels in `select`** | A nil arm blocks forever, which is exactly how you *disable* a case. |
| 3 | **Termination condition** | The loop ends when every source is exhausted, not when the first one is. |
| 4 | **Close is per stream** | The merged stream's close is derived from *all* inputs. |

## Hint

`ok == false` on one arm says that one source is finished. What does the code conclude from it — and what should it conclude about the other source?

## Validate

```bash
make verify
go test -race ./...
```
