# Payload Scratch

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Every audit event is serialised onto a scratch byte slice borrowed from a `sync.Pool`, because allocating a buffer per event would double the garbage the service produces. The pool hands back whatever the previous caller returned — including its contents and, crucially, its length.

The code in [payloadscratch.go](payloadscratch.go) compiles and encodes the first event of the process correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Encode` so that:

1. A record contains only the fields passed to that call.
2. The scratch slice is still borrowed from and returned to the pool.
3. `Encode(nil)` returns the empty string.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
e.Encode([]string{"a", "b"})   => "a;b;"
```

**Example 2:**

```
e.Encode([]string{"a"}); e.Encode([]string{"b"})   => "a;", then "b;"
```

**Example 3:**

```
e.Encode(nil)   => ""
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Length vs capacity** | `buf[:0]` keeps the allocated array — the point of pooling — and drops the stale contents. |
| 2 | **`Get` returns a used object** | Only `New` produces a fresh one, which is why call number one always looks fine. |
| 3 | **`append` continues** | It writes *after* the current length; a non-zero length is the whole bug. |
| 4 | **Reset on borrow** | Resetting where you `Get` covers every path that ever puts an object back. |

## Hint

Write down `len(buf)` at the top of the second `Encode` call.

## Validate

```bash
make verify
go test -race ./...
```
