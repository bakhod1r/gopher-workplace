# Making It Fit, Then Adding to It

**Level:** junior  
**Topic:** 12-design-patterns-in-go — decorator + adapter

## Context

A library hands you `*Chunks`: it produces whole strings, one `Next()` at a time,
and has never heard of `io.Reader`. Everything you want to do with it —
`io.Copy`, `io.ReadAll`, hashing, compressing — speaks `io.Reader`.

An **adapter** makes it fit. Once it fits, **decorators** can be stacked around
it: count the bytes, transform them, and the source still knows nothing about any
of it. Two patterns, one interface, and that interface is the reason they compose.

## Task

Implement the stubs in [decorateadaptermix.go](decorateadaptermix.go):

1. `(*chunkReader).Read` — serve from the leftover, pull parts as needed, fill `p`
   as far as it goes, and return `(0, io.EOF)` when the source is exhausted (and
   for every call after that). A part longer than `p` must be delivered across
   several calls with nothing lost; empty parts are skipped.
2. `CountingReader` — adds every byte read to `*n`, changing nothing else.
3. `UpperReader` — uppercases ASCII lowercase letters, passing everything else
   through.
4. `ReadString` — drain a reader into a string.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
io.ReadAll(AsReader(NewChunks("ab", "cd")))
Output: "abcd", nil
```

**Example 2:**

```
r := AsReader(NewChunks("hello")); p := make([]byte, 2)
r.Read(p) ×4
Output: (2,nil) "he", (2,nil) "ll", (1,nil) "o", (0,io.EOF)
```

**Example 3:**

```
var n int; ReadString(CountingReader(UpperReader(AsReader(NewChunks("ab","cd"))), &n))
Output: "ABCD", and n == 4
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Adapter pattern** | It changes the *shape* of an API, not its behaviour: same data, an interface the rest of the world already speaks. |
| 2 | **Decorator pattern** | Same interface in and out, behaviour added around it — which is why decorators stack in any order. |
| 3 | **The `io.Reader` contract** | Fill what you can, return the count, and signal the end with `io.EOF`. `(0, nil)` is legal but useless — callers loop. |
| 4 | **Buffering the leftover** | The caller's buffer size is not yours to choose; anything you cannot deliver now must be kept for the next call. |
| 5 | **`copy` returns the count** | `copy(p, s)` writes `min(len(p), len(s))` bytes and tells you how many — the whole of a `Read` body. |
| 6 | **Sticky EOF** | Once exhausted, every later `Read` must keep saying so. |
| 7 | **Reader-shaped decorators** | `CountingReader` works on `*chunkReader`, on `strings.Reader`, on anything — because it only depends on the interface. |

## Hint

Keep the undelivered tail in `r.rest`. `Read` is: if `rest` is empty pull parts
until one is non-empty (or report EOF), then `copy` and re-slice what is left.

## Validate

```bash
make verify
```
