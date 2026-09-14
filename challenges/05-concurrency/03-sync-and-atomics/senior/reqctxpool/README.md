# Request Context Pool

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The gateway builds a context object for every request and recycles it through a `sync.Pool`. The context carries the tenant, the user and a set of request tags — and it is used to build the audit line, so anything left over from a previous request is attributed to the current customer.

The code in [reqctxpool.go](reqctxpool.go) compiles, resets the context on borrow, and still leaks state between requests. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Handle` so that:

1. An audit line contains only the tenant, user and tags of that call.
2. The context is still borrowed from and returned to the pool.
3. A request with no tags produces an empty tag section.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
g.Handle("acme", "ana", []string{"beta"})   => "acme/ana/beta"
```

**Example 2:**

```
g.Handle("acme", "ana", []string{"beta"}); g.Handle("globex", "bo", nil)   => "globex/bo/"
```

**Example 3:**

```
g.Handle("acme", "", nil)   => "acme//"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Partial resets** | Every mutable field must be cleared, not just the ones you remembered. |
| 2 | **Slices keep their length** | Assigning `""` clears a string; a slice needs `[:0]` to forget its contents. |
| 3 | **`append` continues** | It writes after the existing length, so the old tags stay in front of the new ones. |
| 4 | **Cross-tenant leakage** | The consequence here is one customer's tags on another customer's audit line. |

## Hint

Three fields go into the audit line. Count how many of them the reset actually clears.

## Validate

```bash
make verify
go test -race ./...
```
