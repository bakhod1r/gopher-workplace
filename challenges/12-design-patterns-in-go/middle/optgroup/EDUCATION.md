# Grouped Options

## Intuition

An option is handed a pointer, so its writes are visible the moment it runs.
That makes "run three options, undo if the third fails" impossible after the fact —
there is no undo. The trick is to never let the members touch the real config:
give them a copy, and only if all of them succeed does the copy replace the original.

Because `Group` returns an ordinary `Option`, nesting comes for free: the inner
group is just another member, and it does its own copy-then-commit inside the outer
group's copy.

## Approach

1. `Group` returns a closure over the member list.
2. Inside, take a scratch copy: `scratch := *c`.
3. Run each member against `&scratch`, returning its error immediately.
4. On success, commit with `*c = scratch`.

## Solution

```go
func WithAddr(addr string) Option {
	return func(c *Config) error {
		if addr == "" {
			return ErrEmptyAddr
		}
		c.Addr = addr
		return nil
	}
}

func WithTimeout(d time.Duration) Option {
	return func(c *Config) error {
		if d <= 0 {
			return ErrBadTimeout
		}
		c.Timeout = d
		return nil
	}
}

func WithRetries(n int) Option {
	return func(c *Config) error {
		if n < 0 {
			return ErrBadRetries
		}
		c.Retries = n
		return nil
	}
}

func WithTLS() Option {
	return func(c *Config) error {
		c.TLS = true
		return nil
	}
}

func Group(opts ...Option) Option {
	return func(c *Config) error {
		scratch := *c
		for _, opt := range opts {
			if err := opt(&scratch); err != nil {
				return err
			}
		}
		*c = scratch
		return nil
	}
}

func New(opts ...Option) (Config, error) {
	c := Config{Addr: "localhost:0", Timeout: 5 * time.Second, Retries: 3}
	for _, opt := range opts {
		if err := opt(&c); err != nil {
			return Config{}, err
		}
	}
	return c, nil
}
```

## Walkthrough

`Group(WithRetries(7), WithTLS(), WithTimeout(-1))` copies the config, sets
`Retries` and `TLS` on the copy, then hits `ErrBadTimeout` and returns. The copy is
discarded with the stack frame; the caller's config never saw any of it.

Nesting: the outer group copies, hands `&outerScratch` to the inner group, which
copies *that* and fails — so the inner writes die first, and the outer group then
returns the same error without committing its own scratch.

## Pitfalls

- Applying members directly to `c` and trying to "undo" the successful ones —
  there is no record of their previous values once they have run.
- Saving only the fields the group is expected to touch, which breaks the moment a
  member is added.
- Returning `(c, err)` from `New` on failure instead of the zero `Config`.
- Wrapping the member's error in a way that hides it from `errors.Is`
  (`fmt.Errorf("group: %v", err)` drops the chain — use `%w` or return it as-is).
- Assuming `scratch := *c` deep-copies. It does not: it is safe here only because
  `Config` has no reference-typed fields. Add a `[]string` and the group leaks again.
