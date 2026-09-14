# Render Buffer

## Intuition

`sync.Pool` is a recycling bin, not a factory. `Get` gives you back an object some earlier caller was finished with — with all of its state still in it. The only call that produces a clean object is `New`, and that runs only when the bin happens to be empty.

So the contract is: whoever borrows an object is responsible for putting it into a known state. For a `bytes.Buffer` that is one call — `Reset` — and skipping it means the second invoice starts with the first invoice's contents.

## Approach

1. `Get` the buffer.
2. `Reset` it immediately, before writing anything.
3. Render, snapshot the string, and `Put` the buffer back.
4. Take the string *before* putting the buffer back — after `Put`, another goroutine may already own it.

## Solution

```go
func (r *Renderer) Render(rows []string) string {
	buf := r.pool.Get().(*bytes.Buffer)
	buf.Reset()
	for _, row := range rows {
		buf.WriteString(row)
		buf.WriteByte('\n')
	}
	out := buf.String()
	r.pool.Put(buf)
	return out
}
```

## Walkthrough

- The table tests all construct a fresh `Renderer` and render once, so the pool is empty and `New` hands out a clean buffer — every one of them passes with the bug in place.
- `TestRepeatedRendersAreIndependent` renders 200 invoices through one renderer. Render 1 leaves `INV-0\n` in the buffer; render 2 appends to it and returns `INV-0\nINV-1\n`, and the assertion names the cause.
- `TestConcurrentRenders` keeps 16 goroutines churning the pool so the recycled path is exercised from several Ps.
- Note that `buf.String()` is called before `Put`: taking it afterwards would read a buffer that another goroutine may already be writing.

## Pitfalls

- Resetting in `Put` instead of `Get` — it works only if every code path that returns an object remembers to do it.
- Putting the buffer back with `defer` and then reading `buf.String()` in the return statement: the buffer is returned to the pool before the read.
- Pooling objects with unbounded growth (a buffer that once held a 50 MB invoice keeps that capacity); production pools usually drop oversized objects instead of returning them.
- Removing the pool to "fix" the bug — that trades a correctness bug for an allocation regression on the hottest path in the service.
