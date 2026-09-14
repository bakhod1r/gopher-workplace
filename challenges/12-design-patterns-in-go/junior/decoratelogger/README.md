# Writer Decorators

**Level:** junior  
**Topic:** 12-design-patterns-in-go — decorator

## Context

Two features were asked for on the log pipeline: count what we ship, and prefix
each record. Neither belongs inside the writer that owns the socket. A decorator
implements the same interface as the thing it wraps, adds one behaviour, and
forwards the rest — so both features stack without either knowing about the other.

## Task

Implement the stub(s) in [decoratelogger.go](decoratelogger.go):

1. Implement `Counter.Write`: forward to the wrapped writer, return its result
   **unchanged**, add what it reported to `Bytes`, and count every call in `Writes`
   — including failed and short ones.
2. Implement `Prefixer.Write`: write `Prefix` and the caller's bytes in **one**
   call to the wrapped writer, and report only how many of the caller's bytes
   went out — never counting the prefix, never more than `len(b)`.

Both types must satisfy `io.Writer` and must compose with each other.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
c := &Counter{W: buf}
c.Write([]byte("abc")); c.Write([]byte("de"))
Output: buf holds "abcde", c.Bytes == 5, c.Writes == 2
```

**Example 2:**

```
p := &Prefixer{W: buf, Prefix: "> "}
p.Write([]byte("hi"))
Output: 2, nil      // buf holds "> hi"; the prefix is not the caller's bytes
```

**Example 3:**

```
c := &Counter{W: buf}
p := &Prefixer{W: c, Prefix: "> "}
p.Write([]byte("hi"))
Output: buf holds "> hi", c.Bytes == 4
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Decorator pattern** | The wrapper implements the same interface as the wrapped value, so callers cannot tell them apart. |
| 2 | **io.Writer contract** | Returning `n < len(p)` obliges you to return a non-nil error; the counted `n` must be the inner writer's, not `len(p)`. |
| 3 | **Forwarding errors** | A decorator observes; it does not decide. The inner result travels back untouched. |
| 4 | **Composition** | `Prefixer` wrapping `Counter` wrapping a buffer is three writers in a chain, each seeing what the one outside it emitted. |
| 5 | **Pointer receivers** | Counting mutates the wrapper, so `Write` must be on `*Counter` for the count to survive. |

## Hint

`Prefixer` writes more bytes than the caller gave it. Decide what to report before
you write, not after.

## Validate

```bash
make verify
```
