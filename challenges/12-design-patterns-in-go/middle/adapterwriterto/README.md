# Rows to io.WriterTo

**Level:** middle  
**Topic:** 12-design-patterns-in-go — adapter

## Context

Result sets arrive as `Next() (string, bool)`. The export endpoint wants to hand
something to `io.Copy`, which prefers an `io.WriterTo` — a source that knows how to
push itself into a writer. Adapting the result set gives the exporter a streaming
path with no intermediate slice, and a second adapter turns the same `Dump` into a
plain `io.Reader` for the callers that need one.

## Task

Implement the stub(s) in [adapterwriterto.go](adapterwriterto.go):

1. Implement `Dump.WriteTo`: write each remaining row followed by `"\n"`, return
   the **total bytes written** and the first error, stopping at that error.
   Report what actually landed on a short write, with `io.ErrShortWrite`.
   A nil `Rows` writes nothing.
2. Implement `Reader.Read`: render the whole set once through `WriteTo`, then serve
   the bytes from memory, reporting `io.EOF` when they run out.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Dump{R: &SliceRows{Data: []string{"a", "bb"}}}.WriteTo(buf)
Output: 5, nil; buf holds "a\nbb\n"
```

**Example 2:**

```
Input:  Dump{R: &SliceRows{Data: []string{"", "x", ""}}}.WriteTo(buf)
Output: 4, nil; buf holds "\nx\n\n"      // an empty row is still a line
```

**Example 3:**

```
r := &Reader{D: Dump{R: &SliceRows{Data: []string{"a", "bb"}}}}
io.ReadAll(r)
Output: "a\nbb\n", nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Adapter pattern** | One adaptee, two target interfaces — and the second adapter can be written in terms of the first. |
| 2 | **io.WriterTo** | Returning `int64` and pushing into the writer is what lets `io.Copy` skip its own buffer. |
| 3 | **Byte accounting** | The count must reflect what the writer accepted, not what was offered. |
| 4 | **Short writes** | `n < len(p)` with no error from the writer is still a short write; the adapter reports `io.ErrShortWrite`. |
| 5 | **Stopping at the first error** | Consuming more rows after a failed write loses them — the rows cannot be replayed. |
| 6 | **One-shot sources** | `Rows` can only be walked once, so `Reader` has to render exactly once and remember the bytes. |

## Hint

`Reader` does not need to know anything about rows.

## Validate

```bash
make verify
```
