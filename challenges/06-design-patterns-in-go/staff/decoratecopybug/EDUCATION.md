# Copying Every Buffer

## Intuition

`strings.ReplaceAll(string(p), …)` converts the caller's bytes to a string — a full
heap copy — then compares `clean != string(p)`, converting again. Both happen
whether or not the payload contains anything to redact, so the decorator's cost is
proportional to traffic rather than to matches.

The `bytes` package exists exactly for this: it works on the slice the caller already
owns, and `bytes.ReplaceAll` allocates only when it actually has a replacement to
make. Checking `bytes.Contains` first turns the common path into a plain forward.

The empty-secret case is not a rounding error: `ReplaceAll(s, "", "***")` inserts
`***` between every byte of the payload, so an unconfigured redactor destroys the log.

## Approach

1. Start with `out := p` — the untouched forward.
2. Only when `Secret` is non-empty *and* present, count the hit and build the
   redacted copy with `bytes.ReplaceAll`.
3. Write `out` directly to the wrapped writer.
4. Return `len(p)` and the inner error.

## Solution

```go
func (r *Redactor) Write(p []byte) (int, error) {
	out := p
	if r.Secret != "" && bytes.Contains(p, []byte(r.Secret)) {
		r.Hits++
		out = bytes.ReplaceAll(p, []byte(r.Secret), []byte("***"))
	}
	if _, err := r.W.Write(out); err != nil {
		return 0, err
	}
	return len(p), nil
}
```

`[]byte(r.Secret)` does not allocate here: the compiler recognises the conversion as
an argument to `bytes.Contains`/`bytes.ReplaceAll` and keeps it on the stack.

## Walkthrough

At 64 KiB the buggy version copies 64 KiB twice per call and reports a non-zero
allocation count for a payload with no secret at all; the fixed version reports 0 —
`bytes.Contains` scans without allocating and the slice is forwarded as-is. On the
rare dirty write, one allocation builds the redacted copy, which the ceiling of 2
allows.

`Hits` counts the *call*, not the matches, which is why the counter is incremented
once next to the `Contains` check rather than per replacement.

## Pitfalls

- Keeping the string conversion and only skipping the second one: still one full
  copy per write.
- `if !bytes.Contains(p, secret) { return r.W.Write(p) }` as an early return — it
  reports the inner `n` instead of `len(p)`, which differs when the writer is short.
- Redacting in place with `copy` — the replacement is shorter than the secret, so
  the payload would have to shift, and the caller's buffer is not yours to modify.
- Forgetting the empty-`Secret` guard, which corrupts every byte of every record.
- Measuring only the dirty path, where both versions allocate and look alike.
