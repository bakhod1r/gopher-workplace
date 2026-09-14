package proxycache

import (
	"errors"
	"testing"
)

type counting struct {
	calls int
	fn    func(key string) (string, error)
}

func (c *counting) Load(key string) (string, error) {
	c.calls++
	return c.fn(key)
}

func echo() *counting {
	return &counting{fn: func(k string) (string, error) { return "v:" + k, nil }}
}

func TestFirstLoadIsAMiss(t *testing.T) {
	sub := echo()
	c := NewCache(sub)

	got, err := c.Load("a")
	if got != "v:a" || err != nil {
		t.Fatalf("Load(\"a\") = %q, %v, want \"v:a\", nil", got, err)
	}
	if sub.calls != 1 {
		t.Errorf("subject calls = %d, want 1", sub.calls)
	}
	if c.Misses() != 1 || c.Hits() != 0 {
		t.Errorf("hits, misses = %d, %d, want 0, 1", c.Hits(), c.Misses())
	}
}

func TestSecondLoadIsAHit(t *testing.T) {
	sub := echo()
	c := NewCache(sub)

	c.Load("a")
	got, err := c.Load("a")
	if got != "v:a" || err != nil {
		t.Fatalf("second Load(\"a\") = %q, %v, want \"v:a\", nil", got, err)
	}
	if sub.calls != 1 {
		t.Errorf("subject calls = %d, want 1: a cached key must not reach the subject", sub.calls)
	}
	if c.Hits() != 1 || c.Misses() != 1 {
		t.Errorf("hits, misses = %d, %d, want 1, 1", c.Hits(), c.Misses())
	}
}

func TestDistinctKeysCachedSeparately(t *testing.T) {
	sub := echo()
	c := NewCache(sub)

	for range 3 {
		if got, _ := c.Load("a"); got != "v:a" {
			t.Fatalf("Load(\"a\") = %q, want \"v:a\"", got)
		}
		if got, _ := c.Load("b"); got != "v:b" {
			t.Fatalf("Load(\"b\") = %q, want \"v:b\"", got)
		}
	}
	if sub.calls != 2 {
		t.Errorf("subject calls = %d, want 2 (one per distinct key)", sub.calls)
	}
	if c.Hits() != 4 || c.Misses() != 2 {
		t.Errorf("hits, misses = %d, %d, want 4, 2", c.Hits(), c.Misses())
	}
}

func TestEmptyValueIsCached(t *testing.T) {
	sub := &counting{fn: func(k string) (string, error) { return "", nil }}
	c := NewCache(sub)

	c.Load("a")
	c.Load("a")
	if sub.calls != 1 {
		t.Errorf("subject calls = %d, want 1: an empty string is a real cached value, not a missing entry", sub.calls)
	}
	if c.Hits() != 1 {
		t.Errorf("Hits() = %d, want 1", c.Hits())
	}
}

var errBoom = errors.New("boom")

func TestErrorIsReturnedAndNotCached(t *testing.T) {
	sub := &counting{fn: func(k string) (string, error) { return "", errBoom }}
	c := NewCache(sub)

	if _, err := c.Load("a"); !errors.Is(err, errBoom) {
		t.Fatalf("Load = %v, want errBoom", err)
	}
	if _, err := c.Load("a"); !errors.Is(err, errBoom) {
		t.Fatalf("second Load = %v, want errBoom", err)
	}
	if sub.calls != 2 {
		t.Errorf("subject calls = %d, want 2: a failed load must not be cached", sub.calls)
	}
	if c.Misses() != 2 || c.Hits() != 0 {
		t.Errorf("hits, misses = %d, %d, want 0, 2", c.Hits(), c.Misses())
	}
}

func TestRecoveryAfterAnError(t *testing.T) {
	fail := true
	sub := &counting{fn: func(k string) (string, error) {
		if fail {
			return "", errBoom
		}
		return "ok", nil
	}}
	c := NewCache(sub)

	c.Load("a")
	fail = false
	if got, err := c.Load("a"); got != "ok" || err != nil {
		t.Fatalf("Load after recovery = %q, %v, want \"ok\", nil", got, err)
	}
	if got, _ := c.Load("a"); got != "ok" {
		t.Errorf("Load = %q, want \"ok\" from the cache", got)
	}
	if sub.calls != 2 {
		t.Errorf("subject calls = %d, want 2", sub.calls)
	}
}

func TestInvalidate(t *testing.T) {
	sub := echo()
	c := NewCache(sub)

	c.Load("a")
	c.Load("a")
	c.Invalidate("a")
	c.Load("a")
	if sub.calls != 2 {
		t.Errorf("subject calls = %d, want 2: Invalidate must force the next Load to miss", sub.calls)
	}

	c.Invalidate("never-cached") // must not panic or disturb anything
	if got, _ := c.Load("a"); got != "v:a" {
		t.Errorf("Load(\"a\") = %q, want \"v:a\"", got)
	}
	if sub.calls != 2 {
		t.Errorf("subject calls = %d, want 2 after invalidating an unknown key", sub.calls)
	}
}

func TestCacheSatisfiesLoader(t *testing.T) {
	var l Loader = NewCache(echo())
	if got, _ := l.Load("k"); got != "v:k" {
		t.Errorf("through the Loader interface, Load(\"k\") = %q, want \"v:k\"", got)
	}
}

func TestHitPathDoesNotAllocate(t *testing.T) {
	sub := echo()
	c := NewCache(sub)
	c.Load("hot")

	allocs := testing.AllocsPerRun(1000, func() {
		if _, err := c.Load("hot"); err != nil {
			t.Fatal(err)
		}
	})
	if allocs > 0 {
		t.Errorf("cache hit allocated %.1f times per call, want 0: a hit is a map read and nothing more", allocs)
	}
}
