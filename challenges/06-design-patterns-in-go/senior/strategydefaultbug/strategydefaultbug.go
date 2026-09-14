// Package strategydefaultbug — Gopher Workplace challenge.
package strategydefaultbug

// Retry decides how long to wait before attempt n (1-based), in milliseconds.
type Retry func(attempt int) int

// Fixed waits the same amount before every attempt.
func Fixed(ms int) Retry {
	return func(int) int { return ms }
}

// Exponential doubles the wait for each attempt: base, 2*base, 4*base, …
func Exponential(base int) Retry {
	return func(attempt int) int {
		wait := base
		for range attempt - 1 {
			wait *= 2
		}
		return wait
	}
}

// DefaultRetry is used whenever a caller supplies no strategy.
var DefaultRetry = Fixed(100)

// Client runs an operation with a retry strategy.
type Client struct {
	strategy Retry
	maxTries int
}

// NewClient returns a client using the given strategy, or DefaultRetry when
// strategy is nil.
func NewClient(strategy Retry, maxTries int) *Client {
	c := &Client{strategy: strategy, maxTries: maxTries}
	// CHANGE CODE BELOW THIS LINE
	if c.strategy == nil {
		_ = DefaultRetry
	}
	// CHANGE CODE ABOVE THIS LINE
	return c
}

// Waits returns the wait before each attempt, one entry per try.
//
// Examples:
//
//	NewClient(Fixed(50), 3).Waits()       => [50 50 50]
//	NewClient(Exponential(10), 3).Waits() => [10 20 40]
//	NewClient(nil, 3).Waits()             => [100 100 100]
func (c *Client) Waits() []int {
	out := make([]int, 0, c.maxTries)
	for attempt := 1; attempt <= c.maxTries; attempt++ {
		out = append(out, c.strategy(attempt))
	}
	return out
}

// TotalWait sums every wait the client would perform.
func (c *Client) TotalWait() int {
	total := 0
	for _, w := range c.Waits() {
		total += w
	}
	return total
}
