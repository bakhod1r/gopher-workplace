# Chunk Source to io.Reader

**Level:** junior  
**Topic:** 06-design-patterns-in-go — adapter

## Context

The storage layer hands out whole chunks: `Next() (string, bool)`. Everything
downstream — hashing, compression, HTTP bodies — speaks `io.Reader`. Rewriting
either side is out of the question, so an adapter translates between the two
protocols: pull-a-chunk on one side, fill-my-buffer on the other.

## Task

Implement the stub(s) in [adapterreader.go](adapterreader.go):

1. Implement `NewReader`.
2. Implement `Read`: serve what is still buffered, pull the next chunk when the
   buffer runs dry, and keep whatever does not fit for the following call.
3. Report `io.EOF` only when the source is exhausted **and** nothing is buffered;
   skip empty chunks; treat a zero-length `p` as "read nothing, no error".

`EOF` must be sticky: every call after it reports `(0, io.EOF)` again.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r := NewReader(&Chunks{Data: []string{"ab", "cd", "ef"}})
io.ReadAll(r)
Output: "abcdef", nil
```

**Example 2:**

```
r := NewReader(&Chunks{Data: []string{"hello", "world"}})
repeated Read into a 3-byte buffer
Output: "hel", "lo", "wor", "ld", then io.EOF
```

**Example 3:**

```
r := NewReader(&Chunks{Data: []string{"", "ab", ""}})
io.ReadAll(r)
Output: "ab", nil      // empty chunks are not end-of-stream
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Adapter pattern** | Two interfaces, one translation layer: neither the source nor the consumer changes. |
| 2 | **io.Reader contract** | A `Read` may return fewer bytes than asked; only `(0, io.EOF)` means the stream is over. |
| 3 | **Buffering leftovers** | The adapter owns the remainder of a chunk that did not fit, so the source is never asked to rewind. |
| 4 | **copy** | `copy(p, r.rest)` returns how many bytes moved — exactly the `n` to report. |
| 5 | **Empty vs exhausted** | An empty chunk is data-free but not the end; conflating them truncates the stream. |

## Hint

Return as soon as you have put something in `p`. One chunk per call is a perfectly
legal `Read`.

## Validate

```bash
make verify
```
