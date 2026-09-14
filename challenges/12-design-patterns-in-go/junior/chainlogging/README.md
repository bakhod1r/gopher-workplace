# A Chain You Can Watch

**Level:** junior  
**Topic:** 12-design-patterns-in-go — chain of responsibility

## Context

Support keeps asking "which layer swallowed this request?" and the honest answer is
that nobody can see the chain from the outside. The fix is a logging link: each
layer records that it was entered, hands the request on, and records that it came
back. The resulting log reads as a nesting — in, in, in, out, out, out — which makes
the traversal order visible instead of a matter of faith.

## Task

Implement the stub(s) in [chainlogging.go](chainlogging.go):

1. Implement `Wrap`, which returns a `Handler` logging `name+" in"` before
   delegating to `next` and `name+" out"` after, returning `next`'s reply
   unchanged.
2. Implement `Chain`, which wraps `base` once per name so that `names[0]` is the
   **outermost** layer. With no names it returns `base` as-is.

Building a chain must not run it: the log stays empty until `Handle` is called,
and a chain can be handled more than once.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Wrap("a", &log, base).Handle("req")   // base returns "ok"
Output: "ok", log.Entries == ["a in", "a out"]
```

**Example 2:**

```
Input:  Chain(base, &log, "a", "b", "c").Handle("req")
Output: "ok", log.Entries == ["a in", "b in", "c in", "c out", "b out", "a out"]
```

**Example 3:**

```
Input:  Chain(base, &log).Handle("req")
Output: "ok", log.Entries == []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Chain of responsibility** | Each link holds the next one and decides when — and whether — to call it. |
| 2 | **Closures over parameters** | The returned handler captures `name`, `log` and `next`; each `Wrap` call produces its own independent link. |
| 3 | **Call-stack nesting** | Work before the delegate call happens outermost-first, work after it innermost-first; one function produces both halves of the log. |
| 4 | **Building right to left** | To make `names[0]` outermost you wrap starting from the last name, because the chain is assembled from the inside out. |
| 5 | **Construction vs execution** | `Chain` only assembles handlers; nothing runs until someone calls `Handle`. |
| 6 | **Pointer receivers** | `*Log` is shared by every link, so all of them append to the same slice. |

## Hint

The reversed loop is in `Chain`, not in `Wrap` — think about which name has to be
wrapped first for it to end up on the *inside*.

## Validate

```bash
make verify
```
