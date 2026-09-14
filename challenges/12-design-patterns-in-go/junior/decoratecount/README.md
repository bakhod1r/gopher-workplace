# Reader Decorators

**Level:** junior  
**Topic:** 12-design-patterns-in-go — decorator

## Context

Uploads need two guards: know how much came in, and refuse to read more than the
quota. Both are wrappers around whatever reader the transport hands over, so they
work the same for a file, a socket, or a test string.

## Task

Implement the stub(s) in [decoratecount.go](decoratecount.go):

1. Implement `CountingReader.Read`: forward to the wrapped reader and return its
   result **unchanged** — `io.EOF` included — while accumulating `Bytes` and
   counting every call in `Reads`.
2. Implement `LimitedReader.Read`: when the budget `N` is exhausted, report
   `io.EOF` **without reading** the wrapped reader; otherwise read at most the
   remaining budget and decrement `N` by what came back.

Both must satisfy `io.Reader` and work under `io.ReadAll`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
c := &CountingReader{R: strings.NewReader("hello")}
io.ReadAll(c)
Output: "hello", nil; c.Bytes == 5
```

**Example 2:**

```
l := &LimitedReader{R: strings.NewReader("hello"), N: 3}
io.ReadAll(l)
Output: "hel", nil
```

**Example 3:**

```
c := &CountingReader{R: strings.NewReader("hello world")}
l := &LimitedReader{R: c, N: 5}
io.ReadAll(l)
Output: "hello"; c.Bytes == 5      // the source is never asked for more
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Decorator pattern** | Same interface in, same interface out; the wrapper adds one behaviour and forwards the rest. |
| 2 | **io.Reader contract** | `(0, io.EOF)` is a normal result, not a failure — a decorator that converts it breaks every caller. |
| 3 | **Reslicing the buffer** | `p[:n]` is how a limit is enforced: hand the inner reader a shorter view instead of trimming afterwards. |
| 4 | **Short reads** | A reader may return fewer bytes than asked without an error; the budget must follow what actually came back. |
| 5 | **Composition** | Stacking readers means each one only asks the one below for what it still needs. |

## Hint

`LimitedReader` decides how much to allow **before** it reads.

## Validate

```bash
make verify
```
