# The Buffer That Grew Sixty-Four Bytes At A Time

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The log encoder builds each record in a hand-rolled buffer so its growth policy is explicit and measurable rather than left to `append`. Short records encode fine. The audit records, which run to a hundred kilobytes, take longer than the request that produced them, and the instrumentation says the encoder copied seventy-eight megabytes to build one hundred kilobytes of output.

## Task

Fix the single planted bug in [growthdoublingbug.go](growthdoublingbug.go):

1. Growth must be geometric, so the total bytes copied while building an n-byte record stay O(n).
2. A single append larger than the current capacity must still fit in one reallocation.
3. Appending 100000 bytes one at a time must copy at most 400000 bytes and reallocate at most 40 times.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  AppendString("hello, "); Append([]byte("world")); String()
Output: "hello, world"
```

**Example 2:**

```
Input:  Append(make([]byte, 100000)) on a fresh buffer; Cap()
Output: at least 100000
```

**Example 3:**

```
Input:  100000 single-byte appends; BytesCopied, Grows
Output: at most 400000, at most 40
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Amortised analysis** | Doubling makes the total copy cost 2n; a fixed increment makes it n^2/(2k). |
| 2 | **Growth must also satisfy the request** | The new capacity has to cover the pending append, however large it is. |
| 3 | **Counting work, not time** | A copy counter turns "it feels slow" into a bound a test can assert. |

## Hint

Ask how many times `grow` runs while a hundred kilobytes are appended one byte at a time.

## Validate

```bash
make verify
```
