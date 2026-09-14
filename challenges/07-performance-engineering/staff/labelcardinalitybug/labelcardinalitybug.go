// Package labelcardinalitybug — Gopher Workplace challenge.
package labelcardinalitybug

import "sort"

// OverflowLabel is the bucket every label beyond the cardinality limit is
// folded into, so the total observation count is never lost.
const OverflowLabel = "__other__"

// Counter aggregates observations by label. A metrics aggregator must survive
// a caller that accidentally puts something unique — a request id, a user id —
// into a label, so it tracks at most Limit distinct labels and folds the rest
// into OverflowLabel.
type Counter struct {
	counts map[string]int64
	limit  int
	total  int64
}

// NewCounter builds a counter that tracks at most limit distinct labels.
// A limit of zero or less means one label only.
//
// Examples:
//
//	NewCounter(2).Distinct() => 0
func NewCounter(limit int) *Counter {
	return &Counter{counts: make(map[string]int64), limit: max(limit, 1)}
}

// Observe records one observation for label.
//
// A label that is already tracked is always counted under its own name. A new
// label is tracked while there is room under the limit, and folded into
// OverflowLabel once the counter is full.
//
// Examples:
//
//	c := NewCounter(1); c.Observe("a"); c.Get("a") => 1
//	c := NewCounter(1); c.Observe("a"); c.Observe("b"); c.Get(OverflowLabel) => 1
//	c := NewCounter(1); c.Observe("a"); c.Observe("b"); c.Distinct() => 2
func (c *Counter) Observe(label string) {
	c.total++
	// CHANGE CODE BELOW THIS LINE
	c.counts[label]++
	// CHANGE CODE ABOVE THIS LINE
}

// ObserveAll records one observation for every label in labels.
//
// Examples:
//
//	c := NewCounter(4); c.ObserveAll([]string{"a", "a", "b"}); c.Get("a") => 2
func (c *Counter) ObserveAll(labels []string) {
	for _, l := range labels {
		c.Observe(l)
	}
}

// Get reports the count recorded for label.
func (c *Counter) Get(label string) int64 { return c.counts[label] }

// Distinct reports how many label buckets the counter is holding, including
// OverflowLabel. It must never exceed the limit by more than that one bucket.
func (c *Counter) Distinct() int { return len(c.counts) }

// Total reports how many observations were recorded overall.
func (c *Counter) Total() int64 { return c.total }

// Entry is one label and its count.
type Entry struct {
	Label string
	Count int64
}

// Top reports the n highest-count labels, most frequent first, ties broken by
// label name.
//
// Examples:
//
//	c := NewCounter(8); c.ObserveAll([]string{"a", "a", "b"}); c.Top(1) => [{a 2}]
func (c *Counter) Top(n int) []Entry {
	out := make([]Entry, 0, len(c.counts))
	for l, v := range c.counts {
		out = append(out, Entry{Label: l, Count: v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Label < out[j].Label
	})
	return out[:min(n, len(out))]
}
