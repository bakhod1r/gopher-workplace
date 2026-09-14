package labelcardinalitybug

import (
	"strconv"
	"testing"
)

func TestCountsKnownLabels(t *testing.T) {
	c := NewCounter(8)
	c.ObserveAll([]string{"get", "get", "put"})
	if c.Get("get") != 2 {
		t.Errorf("Get(get) = %d, want 2", c.Get("get"))
	}
	if c.Get("put") != 1 {
		t.Errorf("Get(put) = %d, want 1", c.Get("put"))
	}
	if c.Total() != 3 {
		t.Errorf("Total = %d, want 3", c.Total())
	}
}

func TestTopOrdersByCountThenName(t *testing.T) {
	c := NewCounter(8)
	c.ObserveAll([]string{"b", "b", "a", "a", "c"})
	got := c.Top(3)
	want := []Entry{{"a", 2}, {"b", 2}, {"c", 1}}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Top(3)[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestOverflowFoldsNewLabels(t *testing.T) {
	c := NewCounter(2)
	c.ObserveAll([]string{"get", "put"})
	c.ObserveAll([]string{"req-1", "req-2", "req-3"})
	if c.Distinct() != 3 {
		t.Errorf("Distinct = %d, want 3 (get, put, %s) — labels beyond the limit were tracked individually", c.Distinct(), OverflowLabel)
	}
	if c.Get(OverflowLabel) != 3 {
		t.Errorf("Get(%s) = %d, want 3 — overflowing observations were not folded", OverflowLabel, c.Get(OverflowLabel))
	}
	if c.Get("get") != 1 || c.Get("put") != 1 {
		t.Errorf("tracked labels = (%d, %d), want (1, 1)", c.Get("get"), c.Get("put"))
	}
}

func TestKnownLabelsKeepCountingAfterOverflow(t *testing.T) {
	c := NewCounter(2)
	c.ObserveAll([]string{"get", "put"})
	c.Observe("req-1")
	c.Observe("get")
	if c.Get("get") != 2 {
		t.Errorf("Get(get) = %d, want 2 — an already tracked label must never be folded into %s", c.Get("get"), OverflowLabel)
	}
}

func TestHighCardinalityStaysBounded(t *testing.T) {
	const (
		limit = 100
		n     = 100_000
	)
	c := NewCounter(limit)
	// Two hot labels arrive first and must keep their own buckets.
	for i := 0; i < 1000; i++ {
		c.Observe("get")
		c.Observe("put")
	}
	// Then a caller leaks a request id into the label.
	for i := 0; i < n; i++ {
		c.Observe("req-" + strconv.Itoa(i))
	}
	if c.Distinct() > limit+1 {
		t.Errorf("Distinct = %d, want at most %d — the map grew with the number of distinct labels", c.Distinct(), limit+1)
	}
	if c.Total() != 2000+n {
		t.Errorf("Total = %d, want %d — observations were dropped instead of folded", c.Total(), 2000+n)
	}
	top := c.Top(2)
	if len(top) != 2 || top[0].Label != OverflowLabel || top[0].Count < int64(n-limit) {
		t.Errorf("Top(2)[0] = %v, want %s with at least %d", top[0], OverflowLabel, n-limit)
	}
	if top[1].Label != "get" || top[1].Count != 1000 {
		t.Errorf("Top(2)[1] = %v, want {get 1000}", top[1])
	}
}

func TestTotalIsPreserved(t *testing.T) {
	c := NewCounter(1)
	for i := 0; i < 50; i++ {
		c.Observe("id-" + strconv.Itoa(i))
	}
	var sum int64
	for _, e := range c.Top(c.Distinct()) {
		sum += e.Count
	}
	if sum != c.Total() {
		t.Errorf("sum of buckets = %d, want Total %d", sum, c.Total())
	}
}
