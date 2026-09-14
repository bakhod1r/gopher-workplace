# The Decorator That Swallows Flush

**Level:** staff  
**Topic:** 06-design-patterns-in-go — decorator

## Context

Exports are written through `bufio.Writer`, wrapped in a `Counter` for metrics. The
byte counts are right, the files are almost right — every export is missing its last
few bytes, and the amount missing changes from run to run. Wrapping the buffered
writer directly, without the counter, produces complete files.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[decoratepassthroughbug.go](decoratepassthroughbug.go). Find it and fix it.

`Flush` must reach the wrapped writer when that writer can flush — forwarding its
error — and report success when it cannot. The graded test writes up to 1 MiB in
chunks through a 4 KiB buffer and requires **every byte** to arrive; `Flush` must
also stay allocation-free.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
bw := bufio.NewWriterSize(sink, 64)
c := &Counter{W: bw}
c.Write([]byte("buffered")); c.Flush()

Want: sink holds "buffered"
Got:  sink is empty
```

**Example 2:**

```
c := &Counter{W: writerWhoseFlushFails}
c.Flush()

Want: "device full"
Got:  nil
```

**Example 3:**

```
c := &Counter{W: &bytes.Buffer{}}
c.Flush()
Output: nil      // a writer that cannot flush: already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Decorator pattern** | A wrapper narrows the wrapped type unless it deliberately forwards the extra capabilities. |
| 2 | **Interface upgrades** | `if f, ok := w.(Flusher); ok` is the standard optional-capability probe — the assertion is only useful if its value is used. |
| 3 | **Comma-ok assertions** | `_, ok :=` discards the very thing the branch exists to call. |
| 4 | **Buffered I/O** | Without a final flush the tail sitting in the buffer is dropped silently: no error, no short write. |
| 5 | **Error forwarding** | `Flush` reports write failures that `Write` never saw, so swallowing its error hides real data loss. |
| 6 | **Failure at scale** | Only the last partial buffer goes missing, so the loss is invisible on small, aligned payloads. |

## Hint

Read what the type assertion binds.

## Validate

```bash
make verify
```
