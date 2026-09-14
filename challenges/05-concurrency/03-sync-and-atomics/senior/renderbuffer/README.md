# Render Buffer

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Invoice rendering runs on every request, so the scratch buffers are recycled through a `sync.Pool` rather than allocated per call. The pool hands out whatever object was last returned to it — which is the entire point, and the entire hazard.

The code in [renderbuffer.go](renderbuffer.go) compiles and renders the first invoice of the process perfectly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Render` so that:

1. A rendered document contains only the rows passed to that call.
2. Buffers are still borrowed from and returned to the pool — do not stop pooling.
3. `Render(nil)` returns the empty string.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r.Render([]string{"a"})                        => "a\n"
```

**Example 2:**

```
r.Render([]string{"a"}); r.Render([]string{"b"})   => "a\n", then "b\n"
```

**Example 3:**

```
r.Render(nil)                                  => ""
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A pooled object is dirty** | `Get` returns a *used* object; only `New` returns a fresh one. |
| 2 | **Reset on borrow** | Resetting on `Get` is safer than on `Put` — it also covers objects put back by other code paths. |
| 3 | **Data leakage** | Here the stale bytes are another customer's invoice; the bug is a privacy incident, not a formatting glitch. |
| 4 | **Why the first call passes** | The first `Get` allocates through `New`, so the failure starts on the second request. |

## Hint

Walk two calls in a row through the same buffer and write down what is in it at the top of the second one.

## Validate

```bash
make verify
go test -race ./...
```
