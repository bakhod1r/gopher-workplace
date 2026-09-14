# Failing Options

## Intuition

Validation belongs where the value enters. Each option already owns its argument,
so it is the only place that knows what "valid" means for that field. `New` stays
dumb: it replays options and forwards the first refusal.

## Approach

1. Each `With…` checks its argument first and returns the sentinel on failure.
2. On success it writes the field and returns `nil`.
3. `New` seeds the defaults, loops, and returns `(nil, err)` the moment an option fails.
4. Return `(client, nil)` only after every option succeeded.

## Solution

```go
func WithBaseURL(url string) Option {
	return func(c *Client) error {
		if url == "" {
			return ErrEmptyBaseURL
		}
		c.BaseURL = url
		return nil
	}
}

func WithTimeout(d time.Duration) Option {
	return func(c *Client) error {
		if d <= 0 {
			return ErrBadTimeout
		}
		c.Timeout = d
		return nil
	}
}

func WithRetries(n int) Option {
	return func(c *Client) error {
		if n < 0 {
			return ErrBadRetries
		}
		c.Retries = n
		return nil
	}
}

func New(opts ...Option) (*Client, error) {
	c := &Client{BaseURL: "http://localhost", Timeout: 5 * time.Second, Retries: 3}
	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}
```

## Walkthrough

`New(WithRetries(-1), WithTimeout(0))` seeds the defaults, runs the first option,
gets `ErrBadRetries`, and returns immediately. The timeout option is never called,
so its error never appears — the caller sees the *first* thing that was wrong.

## Pitfalls

- Collecting every error and returning them joined, when the tests (and the
  contract) ask for the first failure only.
- Returning `(c, err)` on failure, handing the caller a half-configured client.
- Validating inside `New` with a type switch on the option, which defeats the
  pattern — the option is opaque by design.
- Rejecting `WithRetries(0)`: zero retries is a valid choice, only negatives are not.
- Comparing errors with `==` in the caller instead of `errors.Is`, which breaks
  as soon as an option wraps its sentinel.
