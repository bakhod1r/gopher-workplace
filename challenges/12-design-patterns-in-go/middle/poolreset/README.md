# Resetting before reuse

**Level:** middle  
**Topic:** 12-design-patterns-in-go — object pool

## Context

A pool exists to stop re-allocating the expensive part of an object — here, the
capacity of `Data`. But everything else the previous caller wrote is still in
there, and handing it to the next caller is how one request ends up reading
another's bytes. Reset is the price of reuse, and it has to clear *every* field
while keeping the one thing worth keeping.

Where the reset happens is a design choice. Doing it on `Put` means a forgetful
caller cannot leak; doing it on `Get` means a caller that never returns the object
cannot either. This pool resets on `Put`.

## Task

Implement the stubs in [poolreset.go](poolreset.go):

1. `(*Buffer).Reset` — clear `Data`, `Owner`, `Tags` and `Errs`, keeping the
   capacity of `Data`. Idempotent.
2. `Get` — reuse the most recently parked buffer, or allocate one and count it in
   `Created`.
3. `Put` — reset the buffer and park it; `nil` is ignored.
4. `WithBuffer` — borrow, run `fn`, and always return the buffer, including when
   `fn` panics.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
b := &Buffer{Data: append(make([]byte,0,64), "hello"...)}; b.Reset()
Output: len(Data) == 0, cap(Data) == 64
```

**Example 2:**

```
b := p.Get(); b.Owner = "req-1"; p.Put(b); p.Get().Owner
Output: "" — the pool reset it on the way in
```

**Example 3:**

```
p.WithBuffer(func(b *Buffer) { panic("boom") })  // recovered by the caller
p.Idle()
Output: 1 — the buffer came back anyway
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Object pool pattern** | Reuse trades allocation cost for a reset obligation; skipping the reset turns the trade into a bug. |
| 2 | **`s = s[:0]`** | Length goes to zero, the backing array and its capacity stay — the difference between reuse and re-allocation. |
| 3 | **Clearing every field** | A reset that misses one field leaks exactly that field; `*b = Buffer{Data: b.Data[:0]}` makes "every field" structural. |
| 4 | **Reset on Put vs on Get** | Both are defensible; the choice decides whose forgetfulness is survivable. Document it either way. |
| 5 | **LIFO free lists** | Returning the hottest object first keeps the working set small and cache-friendly. |
| 6 | **`defer` for return-to-pool** | A `defer p.Put(b)` survives early returns *and* panics; an unwinding path that skips `Put` drains the pool over time. |
| 7 | **Ownership after Put** | Once returned, the buffer is not yours. Nothing enforces it, so the reset has to make the violation harmless. |

## Hint

`*b = Buffer{Data: b.Data[:0]}` resets every field including ones added later —
save the slice, zero the struct, put the slice back.

## Validate

```bash
make verify
```
