# Pool Reuse

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Rendered rows go straight to the socket without being copied, so the scratch buffers come from a `sync.Pool`. That makes ownership the contract: the bytes returned by `Render` belong to the caller until it calls `Release`.

A buffer returned to the pool while somebody is still reading it is handed to the next caller, who overwrites it — and the first caller ships whatever the second one happened to write. Under concurrency that is one customer's rows inside another customer's response.

The code in [poolreuse.go](poolreuse.go) compiles, renders correctly and reuses buffers. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Render` so that:

1. Rendering produces the wire format, and `Release` returns the buffer.
2. Bytes returned by one `Render` are unaffected by the next one.
3. 32 concurrent renderers never see another request's rows.
4. Released buffers are still reused — the grown capacity comes back.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r.Render([]int{1, 2, 3})  => "1|2|3"
```

**Example 2:**

```
b := Render(1,2,3); Render(9,8,7)  => b is still "1|2|3"
```

**Example 3:**

```
Render, Release, Render            => the second call reuses the buffer
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Put` transfers ownership** | After it, the value may be handed to anyone — including another goroutine. |
| 2 | **Returning aliased memory** | A returned slice shares the pooled array; the pool must not have it back yet. |
| 3 | **Who releases** | The caller, when it is finished — which is what `Release` exists for. |
| 4 | **Corruption at a distance** | Nothing fails where the bug is; the wrong bytes appear in someone else's response. |

## Hint

`Render` returns a slice into the pooled array. Who else is holding that array by the time the caller reads it?

## Validate

```bash
make verify
go test -race ./...
```
