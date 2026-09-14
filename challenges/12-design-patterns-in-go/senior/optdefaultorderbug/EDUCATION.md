# Defaults Last

## Intuition

`applyDefaults` writes unconditionally. Running it after the options makes it the
last writer for every field, so the option list becomes decoration. `New()` still
looks perfect, because with no options there is nothing to overwrite — the test that
catches this must configure something.

The tempting patch is to make `applyDefaults` skip non-zero fields. That trades one
bug for a subtler one: `WithMaxSize(0)` and `WithoutEviction()` both write zero
values, so a zero-check "default" pass silently reverts them. Go has no way to see
the difference between a field the caller set to `0` and one nobody touched.

## Approach

1. Seed the config with the defaults **first**.
2. Apply the options **second**.
3. Keep `applyDefaults` unconditional — ordering is what carries the meaning.

## Solution

```go
func New(opts ...Option) Cache {
	var c Cache
	applyDefaults(&c)
	for _, opt := range opts {
		opt(&c)
	}
	return c
}
```

## Walkthrough

`New(WithMaxSize(10))` with the bug: the option writes `10`, then `applyDefaults`
writes `1024` over it. With the fix, `applyDefaults` writes `1024` into a fresh
`Cache`, and the option overwrites it with `10`. Same two writes, opposite order,
opposite result.

`New(WithMaxSize(0), WithTTL(0))` is the case that rules out the zero-check
alternative: after the fix, both fields end at `0` because the options ran last;
under a "only fill zero fields" default pass they would be restored to 1024 and 1m.

## Pitfalls

- Guarding the defaults with `if c.MaxSize == 0 { … }` — passes the obvious tests,
  breaks every explicit zero.
- Moving the option loop but leaving `applyDefaults` on the return path.
- Using pointer fields (`*int`) to distinguish set from unset — it works, but it
  changes the public API and burdens every caller to solve a problem ordering
  already solves.
- Reading `New()` alone as proof the constructor is correct.
