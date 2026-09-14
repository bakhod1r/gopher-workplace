package stripedhashbug

import (
	"strconv"
	"sync"
	"testing"
)

func TestAddAndGet(t *testing.T) {
	c := New(8)
	c.Add("a", 2)
	c.Add("a", 3)
	c.Add("b", 7)
	if got := c.Get("a"); got != 5 {
		t.Errorf("Get(a) = %d, want 5", got)
	}
	if got := c.Get("b"); got != 7 {
		t.Errorf("Get(b) = %d, want 7", got)
	}
	if got := c.Get("missing"); got != 0 {
		t.Errorf("Get(missing) = %d, want 0", got)
	}
}

func TestTotal(t *testing.T) {
	c := New(4)
	for i := 0; i < 100; i++ {
		c.Add("k"+strconv.Itoa(i), int64(i))
	}
	if got, want := c.Total(), int64(4950); got != want {
		t.Errorf("Total = %d, want %d", got, want)
	}
}

func TestSingleStripeTableStillWorks(t *testing.T) {
	c := New(1)
	c.Add("x", 1)
	c.Add("y", 41)
	if got := c.Total(); got != 42 {
		t.Errorf("Total = %d, want 42", got)
	}
	if got := c.Load(); len(got) != 1 || got[0] != 2 {
		t.Errorf("Load = %v, want [2]", got)
	}
}

// TestKeysSpreadAcrossStripes is the staff dial: at a hundred thousand
// distinct keys every stripe must carry a share of the table, otherwise the
// sharding buys nothing and every writer queues on one mutex.
func TestKeysSpreadAcrossStripes(t *testing.T) {
	const (
		keys    = 100000
		stripes = 16
	)
	c := New(stripes)
	for i := 0; i < keys; i++ {
		c.Add("key-"+strconv.Itoa(i), 1)
	}

	if got, want := c.Total(), int64(keys); got != want {
		t.Fatalf("Total = %d, want %d", got, want)
	}

	load := c.Load()
	fair := keys / stripes
	for i, n := range load {
		if n == 0 {
			t.Fatalf("stripe %d holds no keys (load = %v) — the stripe index collapses every key onto one shard", i, load)
		}
		if n > 4*fair {
			t.Errorf("stripe %d holds %d of %d keys, want at most %d — the keys are not spread across the stripes", i, n, keys, 4*fair)
		}
	}
}

func TestIndexIsStableAndInRange(t *testing.T) {
	c := New(16)
	seen := make(map[int]bool)
	for i := 0; i < 1000; i++ {
		k := "key-" + strconv.Itoa(i)
		idx := c.indexOf(k)
		if idx < 0 || idx >= c.Stripes() {
			t.Fatalf("indexOf(%q) = %d, want a stripe in [0, %d)", k, idx, c.Stripes())
		}
		if idx != c.indexOf(k) {
			t.Fatalf("indexOf(%q) is not stable across calls", k)
		}
		seen[idx] = true
	}
	if len(seen) != c.Stripes() {
		t.Errorf("1000 keys reached %d of %d stripes, want all of them — the index function is throwing the hash away", len(seen), c.Stripes())
	}
}

func TestConcurrentAddsAreExact(t *testing.T) {
	const (
		writers = 8
		perW    = 5000
	)
	c := New(16)
	var wg sync.WaitGroup
	wg.Add(writers)
	for w := 0; w < writers; w++ {
		go func(w int) {
			defer wg.Done()
			for i := 0; i < perW; i++ {
				c.Add("key-"+strconv.Itoa(i), 1)
			}
		}(w)
	}
	wg.Wait()
	if got, want := c.Total(), int64(writers*perW); got != want {
		t.Errorf("Total = %d, want %d — a concurrent increment was lost", got, want)
	}
	if got := c.Get("key-0"); got != writers {
		t.Errorf("Get(key-0) = %d, want %d", got, writers)
	}
}
