# Request Context Pool

## Intuition

A partial reset is more dangerous than no reset at all, because it looks like the problem was considered. Two of the three fields are cleared here, so a reviewer's eye slides over the block — and the field that was missed is the slice, which is exactly the one that cannot be cleared by assigning a zero value in the same shape as the others.

Strings are values: `c.User = ""` really does forget the old user. A slice is a header over an array, and `append` writes at `len(c.Tags)`. Leave the length alone and the previous request's tags stay in front of the new ones — under a different tenant's name.

## Approach

1. Enumerate every mutable field on the pooled object: `Tenant`, `User`, `Tags`.
2. Clear all of them on borrow — `c.Tags = c.Tags[:0]` keeps the capacity, which is the point of pooling.
3. `*c = Ctx{}` is a fine alternative when the object holds no reusable buffers; here it would throw away the tag array on every request.

## Solution

```go
func (g *Gateway) Handle(tenant, user string, tags []string) string {
	c := g.pool.Get().(*Ctx)
	c.Tenant = ""
	c.User = ""
	c.Tags = c.Tags[:0]

	c.Tenant = tenant
	c.User = user
	c.Tags = append(c.Tags, tags...)

	line := c.Tenant + "/" + c.User + "/" + strings.Join(c.Tags, ",")
	g.pool.Put(c)
	return line
}
```

## Walkthrough

- Every table case builds a fresh `Gateway`, so `New` hands out a clean context and the bug is invisible — the shape of nearly every pool bug.
- `TestPooledContextIsClean` sends 200 requests through one gateway; request 2 comes back as `acme/ana/t0,t1` and the assertion names the cause.
- `TestUntaggedRequestAfterTagged` is the worst case in one assertion: a tagless request for `globex` inherits `acme`'s tags, which is a cross-tenant data leak in the audit log.
- `strings.Join` on an empty slice yields `""`, which is why a tagless request legitimately ends in a trailing slash.

## Pitfalls

- Clearing the scalars and forgetting the slice — the planted bug, and the most common form of a partial reset.
- `c.Tags = nil` instead of `c.Tags[:0]`: correct, but it discards the capacity and turns the pool into an allocator.
- Resetting in `Put` rather than `Get`: only correct if every return path remembers.
- Holding a reference to `c` after `Put` (for example, returning `c.Tags` to the caller) — another goroutine may already own it.
