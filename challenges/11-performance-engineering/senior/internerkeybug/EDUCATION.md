# The Interner That Merges Metrics

## Intuition

An interner's map key has to be the identity of the value. Truncating the key to eight bytes makes every pair of names with a common prefix a single entry — and the first one to arrive wins for both.

## Approach

1. Key the map on the whole input.

## Solution

```go
key := string(b)
```

## Walkthrough

`http_requests_total` and `http_requests_failed` share `http_req` as their first eight bytes. The first call stores the full `http_requests_total` under key `http_req`; the second call hits that key and returns `http_requests_total` for the *failed* counter. Keying on the full bytes gives two entries and two correct strings. If you want the hit path to stay allocation-free as well, probe with the conversion inline — `if s, ok := in.m[string(b)]; ok` — because the compiler elides the copy for a map index expression, and only convert for real on the miss path.

## Pitfalls

- Reaching for a hash of `b` as the key without keeping the full bytes to compare; that is the same bug with a longer prefix.
- Worrying about the conversion cost: written as an inline map index it is free, and on the miss path you were allocating the interned string anyway.
- Keeping `b` itself as the stored value — the caller may reuse that buffer, so the stored string must be a real conversion.
