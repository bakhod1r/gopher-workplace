# Trace Span Shipper

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

The tracing agent buffers spans and ships them to the collector in batches to keep the number of export calls sane. When the process shuts down the tracer closes the span stream, and whatever is still buffered belongs to the requests that were in flight — exactly the spans an operator will look for when investigating the shutdown.

Traces are always missing their last few spans.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [telemetrybatch.go](telemetrybatch.go) so that:

1. A batch is shipped as soon as it holds `size` spans.
2. When the stream closes, a partial batch is shipped too.
3. No empty batch is ever shipped.
4. An empty stream ships nothing; a `size` of zero or less means one span per batch.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  spans s1,s2,s3 size 2
Output: [[s1 s2] [s3]]
```

**Example 2:**

```
Input:  spans s1,s2 size 2
Output: [[s1 s2]]
```

**Example 3:**

```
Input:  no spans
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | End of `range` is the last chance | Once the loop exits, nothing else will ever look at the buffer — the flush has to happen right there. |
| 2 | Guard the flush | `len(batch) > 0` is what keeps a stream that ends on a boundary from shipping an empty batch. |
| 3 | Fresh backing array | `batch = nil` after a ship hands the slice away cleanly instead of reusing it under the consumer. |
| 4 | Data loss is silent | The stream ends normally, nothing errors, and the missing spans only show up as gaps in a trace. |

## Hint

Walk through `s1,s2,s3` with size 2 by hand. Where does `s3` end up?

## Validate

```bash
make verify
```
