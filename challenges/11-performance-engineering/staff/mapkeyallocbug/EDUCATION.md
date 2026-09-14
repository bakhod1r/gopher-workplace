# Every Symbol Lookup Allocates A String

## Intuition

Converting `[]byte` to `string` normally copies, because strings are immutable and the bytes are not. The compiler has a special case: in `m[string(b)]` the converted value cannot outlive the index expression, so it is used as a lookup key with no copy at all.

Binding the conversion to `key` and then storing `key` into a map in one branch destroys that. Escape analysis decides per variable, not per path: because `key` *can* be retained, it is heap-allocated on every call — including the overwhelming majority that hit and never reach the store.

## Approach

1. Convert inline in the index expression for the lookup.
2. Convert again inside the miss branch, where a real copy is genuinely needed.

## Solution

```go
i, ok := t.idx[string(name)]
if !ok {
	t.unknown[string(name)] = struct{}{}
}
```

## Walkthrough

The second conversion looks like duplicated work, and on the miss path it is a real allocation — which is correct, because storing a key into a map must retain it, and retaining a view of the decoder's buffer would corrupt the set as soon as the decoder moves on. The point is that the cost is now paid only when a name is genuinely unknown, which happens a handful of times per capture rather than ten million.

`AllocsPerRun` over a hitting probe is what encodes that: zero on the hot path, whatever it takes on the cold one.

## Pitfalls

- Copying the bytes defensively before the lookup; a lookup retains nothing, so the copy protects against nothing.
- `unsafe.String` to dodge the copy on the store path — the map key would then alias a buffer the decoder overwrites.
- Assuming a helper function preserves the optimisation; it does when it inlines and does not when it stops inlining, which is not a property to build a budget on.
