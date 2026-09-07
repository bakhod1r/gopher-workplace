# Pool Zero

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Rendering id lists for the audit log is on the hot path, so the scratch buffers come from a `sync.Pool` rather than the allocator. A pooled buffer is shared across requests *over time*: whatever one request leaves in it, some later request receives. In an audit log that is not a formatting glitch — it is one tenant's ids appearing inside another tenant's record.

The code in [poolzero.go](poolzero.go) compiles and encodes a single call correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Encode` so that:

1. A single call renders `"1,2,3"` and the empty list renders `""`.
2. Repeated calls on the same encoder are independent — no residue from the previous call.
3. 32 goroutines × 5_000 calls through one pool never see another tenant's ids.
4. The buffers are still reused (the capacity survives; only the contents are dropped).
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
e.Encode([]int{1, 2})            => "1,2"
```

**Example 2:**

```
e.Encode([]int{1, 2}); e.Encode([]int{3})  => "1,2" then "3"
```

**Example 3:**

```
e.Encode(nil)                    => ""
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`sync.Pool` recycles state** | `Get` may return a used object; only `New` returns a fresh one. |
| 2 | **Reset on the way in or out** | Someone must clear it — pick one end and do it there consistently. |
| 3 | **`s[:0]` keeps the capacity** | Length zero, same backing array: the whole point of pooling. |
| 4 | **Cross-request leakage** | Reused buffers turn a formatting bug into a data-isolation bug. |

## Hint

`Get` hands back a buffer some earlier call already appended to. What is `len(*p)` at that moment, and where does the next `append` write?

## Validate

```bash
make verify
go test -race ./...
```
