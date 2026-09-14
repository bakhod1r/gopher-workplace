# On-Call Alert Sampler

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

During an incident the alert firehose is millions of events long, and the on-call summary only wants the first handful of pageable alerts. Filtering the entire stream to take five of them wastes the CPU the paging path itself needs, so the take stage has to reach back and shut the upstream stages down as soon as it is satisfied.

## Task

Implement the stubbed function in [alertsampler.go](alertsampler.go) so that:

1. Build a generator stage over `alerts`, a filter stage that forwards only alerts where `keep` is true, and a take stage that collects `sample` of them.
2. Return the collected alerts rendered, in stream order.
3. Stop the generator and the filter as soon as the sample is full — do not drain the rest of the firehose.
4. A `sample` below 1 takes nothing; closing `done` stops every stage.
5. Return an empty (non-nil) slice when nothing is sampled.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  SampleAlerts(open done, ["p1-a" "info-b" "p1-c"], isPage, 2, render)
Output: ["page:p1-a" "page:p1-c"]
```

**Example 2:**

```
Input:  SampleAlerts(open done, ["info-a" "info-b"], isPage, 2, render)
Output: []
```

**Example 3:**

```
Input:  SampleAlerts(closed done, ["p1-a" "p1-b"], isPage, 2, render)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Take stage | Consuming exactly N values and then stopping is a stage, not a loop condition bolted onto the consumer. |
| 2 | Downstream shutdown | A local `stop` channel closed by the consumer propagates *upstream*, which is the only direction that saves work. |
| 3 | Composed or-done | Stages must select on both `done` (the caller's) and `stop` (the take stage's). |
| 4 | Bounded overrun | Unbuffered hops mean at most one value is in flight per stage, so short-circuiting overruns by a constant, not by the stream length. |

## Hint

Make your own `stop := make(chan struct{})` and `defer close(stop)` in the collector. Every upstream `select` lists `<-done`, `<-stop`, and its channel operation.

## Validate

```bash
make verify
```
