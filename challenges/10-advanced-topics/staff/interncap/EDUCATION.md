# The Interner Became A Cache Of Every Request Id

## Intuition

An interner is a cache whose value is its own key. Like any cache it needs an eviction or admission policy, and this one has none: every miss is stored. With a high-cardinality input, the map grows with the stream rather than with the vocabulary.

## Approach

1. Store only while the map holds fewer than `max` names.

## Solution

```go
if len(in.m) < in.max {
	in.m[s] = s
}
```

## Walkthrough

Past the bound, `s` is still returned — a correct, independently owned string — so callers see no change in behaviour, only the loss of sharing for names that arrived late. Names admitted earlier remain in the map and keep being shared, which is what the full-interner test checks through `unsafe.StringData`.

The hit path stays allocation-free because the lookup is written as `in.m[string(b)]`, which the compiler performs without copying. The `s := string(b)` on the miss path does allocate, and must: it becomes a map key and outlives the call.

A fixed admission bound is the simplest policy. It favours the names seen first, which suits vocabularies that stabilise early. A workload whose hot names drift over time wants eviction — an LRU or a periodic reset — rather than admission.

## Pitfalls

- Bounding by bytes held rather than entries without accounting for the map's own overhead per entry.
- Interning `unsafe.String` views of the input buffer to skip the copy; the stored keys then change when the buffer is reused.
- Resetting the whole map when it fills, which throws away the shared strings every caller is already holding and doubles the memory briefly.
