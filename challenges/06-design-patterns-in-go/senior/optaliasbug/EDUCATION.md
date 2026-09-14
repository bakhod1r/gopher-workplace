# Leaking Tags

## Intuition

`WithTags(tags...)` does not copy anything. The variadic parameter is the caller's
own backing array whenever the call site spreads a slice, and the returned closure
captures that header. Assigning `j.Tags = tags` then hands the same array to the
job. Three parties — caller, option, job — now write through one array.

Copying once at option-construction time is not enough on its own either: a single
`Option` value can build many jobs, and they would all share the one copy.

## Approach

1. Copy the tags when the option is created, so the caller's array is released.
2. Copy again per application, so two jobs built from the same option do not share.
3. Both copies stay inside the marker block; `append([]string(nil), …)` needs no import.

## Solution

```go
func WithTags(tags ...string) Option {
	owned := append([]string(nil), tags...) // detach from the caller
	return func(j *Job) {
		j.Tags = append([]string(nil), owned...) // detach per job
	}
}
```

## Walkthrough

In the scheduler loop, `tags = append(tags[:0], spec.Tags...)` reuses one array by
design — that is why it is fast. With the bug, every `Job` points at that array, so
the last iteration's contents win for all of them. With the fix, each option owns a
snapshot taken at call time, and each job owns a snapshot of that.

`WithEnv` was already correct: it writes into the job's own map, allocating it on
first use, and never stores a map the caller holds.

## Pitfalls

- Copying only once (at option creation) and passing the same slice to every job —
  fixes the caller aliasing, not the job-to-job aliasing.
- Using `j.Tags = tags[:len(tags):len(tags)]`: full-slice expression stops `append`
  from clobbering, but the existing elements are still shared.
- `copy(j.Tags, tags)` into a nil destination, which copies zero elements.
- Assuming variadic means "copied" — Go only allocates a fresh array when the
  arguments are written out individually, not when a slice is spread with `...`.
