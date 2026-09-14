# Trace Span Sampler

**Level:** middle
**Topic:** 05-concurrency → 02-channels

## Context

The tracing agent cannot ship every span the service produces — the collector would fall over and the bill would follow. A head-based sampler sits between the instrumentation and the exporter, keeping a fixed fraction of spans and throwing the rest away as cheaply as possible.

## Task

Implement the stubbed function in [telemetrysampler.go](telemetrysampler.go) so that:

1. The first span is always kept, then every `n`-th span after it.
2. Dropped spans are discarded immediately — never queued for later.
3. An `n` of one or less keeps the whole stream.
4. The returned channel is closed once `spans` is drained.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  spans s1..s5, n 2
Output: s1 s3 s5
```

**Example 2:**

```
Input:  spans s1,s2,s3, n 3
Output: s1
```

**Example 3:**

```
Input:  spans s1,s2, n 1
Output: s1 s2
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Counter inside the goroutine | The counter belongs to the stage, not the package — one goroutine reads and writes it, so it needs no atomics. |
| 2 | Dropping is free | Not sending is how you drop. There is no "delete from a channel". |
| 3 | Backpressure only on kept spans | The producer is slowed only when a *kept* span waits for the exporter — that is the point of sampling. |
| 4 | Normalise the parameter first | Clamping `n` once at the top beats guarding a modulo by zero on every span. |

## Hint

Clamp `n` to at least 1 before starting the goroutine. Keep a `seen` counter and send when `seen%n == 0`; increment it for every span, kept or not.

## Validate

```bash
make verify
```
