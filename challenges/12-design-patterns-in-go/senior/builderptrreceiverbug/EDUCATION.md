# The One Value Receiver

## Intuition

`func (b Builder) Body(s string) *Builder` receives a **copy**. It sets `body` on
that copy and returns its address, so the caller's builder never sees the write.
In a single chained expression the returned pointer carries the rest of the chain,
which is why the fluent form appears to work — the bug only shows when the caller
keeps using the original variable.

There is a second failure hiding in the same copy: `Builder` holds a `[]string`, and
copying the struct copies the slice header. The copy and the original share one
backing array, so appends through one can be visible — or lost — through the other,
depending on capacity.

## Approach

1. Give `Body` a pointer receiver like every other setter.
2. Return `b` itself, not the address of a local copy.

## Solution

```go
func (b *Builder) Body(s string) *Builder {
	b.body = s
	return b
}
```

## Walkthrough

```go
b := NewBuilder("/x")
b.Header("A", "1")
b.Body("payload")   // bug: writes to a copy, discards it
b.Header("B", "2")
b.Build()           // Body ""
```

With the pointer receiver, `Body` writes into the same struct `Header` and `Method`
write into, so all four statements accumulate on one builder and `Build` sees them all.

`TestHeadersNotSharedAfterBody` covers the aliasing half: with the bug, `c := b.Body("hi")`
returns a copy whose `headers` header still points at `b`'s array; appending through `c`
writes into memory `b` no longer tracks, so `b` never grows to include `"B: 2"`.

## Pitfalls

- "It chains, so it must be fine" — the return type says nothing about the receiver.
- Fixing it as `func (b Builder) Body(s string) Builder`, a value-semantics builder.
  That is a legitimate design, but then *every* method must return a value and the
  caller must reassign — mixing the two styles is what caused this.
- Returning `&b` from a value receiver on purpose to get "copy-on-write" behaviour,
  while the slice fields keep sharing memory.
- Trying to prove the code correct with a one-expression test.
