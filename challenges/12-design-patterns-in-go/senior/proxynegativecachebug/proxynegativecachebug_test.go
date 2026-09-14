package proxynegativecachebug

import (
	"errors"
	"strconv"
	"testing"
)

var errDown = errors.New("origin unreachable")

// origin returns a subject that fails while *down is true and otherwise answers
// with a fresh version, so a stale or fabricated answer is visible in the value.
func origin(calls *int, down *bool) Loader {
	return LoaderFunc(func(k string) (string, error) {
		*calls++
		if *down {
			return "", errDown
		}
		return k + "-v" + strconv.Itoa(*calls), nil
	})
}

func TestMissThenHit(t *testing.T) {
	calls, down := 0, false
	c := NewCache(origin(&calls, &down))

	if got, err := c.Load("a"); got != "a-v1" || err != nil {
		t.Fatalf("Load = %q, %v, want \"a-v1\", nil", got, err)
	}
	if got, err := c.Load("a"); got != "a-v1" || err != nil {
		t.Fatalf("second Load = %q, %v, want the cached \"a-v1\", nil", got, err)
	}
	if calls != 1 {
		t.Errorf("origin calls = %d, want 1", calls)
	}
	if c.Hits() != 1 || c.Misses() != 1 {
		t.Errorf("hits, misses = %d, %d, want 1, 1", c.Hits(), c.Misses())
	}
}

// TestFailureIsNotCached is the heart of it: a failed load must leave the cache
// exactly as it was, so the next call for that key reaches the subject again.
func TestFailureIsNotCached(t *testing.T) {
	calls, down := 0, true
	c := NewCache(origin(&calls, &down))

	for i := range 3 {
		got, err := c.Load("x")
		if !errors.Is(err, errDown) {
			t.Fatalf("Load #%d = %q, %v; want \"\", errDown. "+
				"A failed load must not be remembered — caching the failure turns a transient "+
				"outage into a key that answers %q with no error forever.", i+1, got, err, got)
		}
	}
	if calls != 3 {
		t.Errorf("origin calls = %d, want 3: every call must retry the subject", calls)
	}
	if c.Len() != 0 {
		t.Errorf("Len() = %d after three failures, want 0: nothing may be stored for a key that never loaded", c.Len())
	}
}

func TestRecoveryAfterAnOutage(t *testing.T) {
	calls, down := 0, true
	c := NewCache(origin(&calls, &down))

	if _, err := c.Load("x"); !errors.Is(err, errDown) {
		t.Fatalf("Load while down = %v, want errDown", err)
	}

	down = false
	got, err := c.Load("x")
	if err != nil {
		t.Fatalf("Load after recovery = %v, want nil", err)
	}
	if got != "x-v2" {
		t.Errorf("Load after recovery = %q, want the real value \"x-v2\"; "+
			"the cache answered from the failed load instead of consulting the recovered subject", got)
	}
	if got, _ := c.Load("x"); got != "x-v2" {
		t.Errorf("Load after recovery = %q, want the now-cached \"x-v2\"", got)
	}
	if calls != 2 {
		t.Errorf("origin calls = %d, want 2", calls)
	}
}

// TestEmptyValueIsCached guards the fix from over-correction: "" is a perfectly
// good value. What must not be cached is a *failure*, not an empty string.
func TestEmptyValueIsCached(t *testing.T) {
	calls := 0
	c := NewCache(LoaderFunc(func(k string) (string, error) {
		calls++
		return "", nil
	}))

	for range 3 {
		got, err := c.Load("blank")
		if got != "" || err != nil {
			t.Fatalf("Load = %q, %v, want \"\", nil", got, err)
		}
	}
	if calls != 1 {
		t.Errorf("origin calls = %d, want 1: a successful load of \"\" is still a value worth caching", calls)
	}
	if c.Len() != 1 {
		t.Errorf("Len() = %d, want 1", c.Len())
	}
}

func TestKeysAreIndependent(t *testing.T) {
	calls := 0
	c := NewCache(LoaderFunc(func(k string) (string, error) {
		calls++
		if k == "bad" {
			return "", errDown
		}
		return "v:" + k, nil
	}))

	if _, err := c.Load("bad"); !errors.Is(err, errDown) {
		t.Fatalf("Load(\"bad\") = %v, want errDown", err)
	}
	if got, _ := c.Load("good"); got != "v:good" {
		t.Errorf("Load(\"good\") = %q, want \"v:good\"", got)
	}
	if _, err := c.Load("bad"); !errors.Is(err, errDown) {
		t.Errorf("Load(\"bad\") again = %v, want errDown", err)
	}
	if c.Len() != 1 {
		t.Errorf("Len() = %d, want 1: only \"good\" belongs in the cache", c.Len())
	}
}

func TestInvalidate(t *testing.T) {
	calls, down := 0, false
	c := NewCache(origin(&calls, &down))

	c.Load("a")
	c.Invalidate("a")
	c.Invalidate("never-loaded")
	if got, _ := c.Load("a"); got != "a-v2" {
		t.Errorf("Load after Invalidate = %q, want the reloaded \"a-v2\"", got)
	}
	if calls != 2 {
		t.Errorf("origin calls = %d, want 2", calls)
	}
}

// TestAtScale drives 20k keys through a full outage and recovery: nothing may be
// retained from the outage, and every key must load for real once the origin is
// back.
func TestAtScale(t *testing.T) {
	const keys = 20_000

	calls, down := 0, true
	c := NewCache(LoaderFunc(func(k string) (string, error) {
		calls++
		if down {
			return "", errDown
		}
		return "v:" + k, nil
	}))

	for i := range keys {
		if _, err := c.Load(strconv.Itoa(i)); !errors.Is(err, errDown) {
			t.Fatalf("Load(%d) during the outage = %v, want errDown", i, err)
		}
	}
	if calls != keys {
		t.Fatalf("origin calls = %d during the outage, want %d", calls, keys)
	}
	if c.Len() != 0 {
		t.Fatalf("Len() = %d after the outage, want 0: %d failures were stored as if they were values",
			c.Len(), c.Len())
	}

	down = false
	poisoned := 0
	for i := range keys {
		k := strconv.Itoa(i)
		got, err := c.Load(k)
		if err != nil {
			t.Fatalf("Load(%s) after recovery = %v, want nil", k, err)
		}
		if got != "v:"+k {
			poisoned++
		}
	}
	if poisoned != 0 {
		t.Errorf("%d of %d keys answered with something other than the origin's value after recovery: "+
			"the outage left the cache serving fabricated results", poisoned, keys)
	}
	if calls != 2*keys {
		t.Errorf("origin calls = %d after recovery, want %d", calls, 2*keys)
	}
	if c.Len() != keys {
		t.Errorf("Len() = %d, want %d", c.Len(), keys)
	}
}
