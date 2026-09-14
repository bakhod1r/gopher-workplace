package proxystalebug

import (
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

const ttl = 100 * time.Millisecond

// version returns a subject whose answer changes every time it is called, so a
// stale read is visible in the value itself.
func version(calls *int) Loader {
	return LoaderFunc(func(k string) (string, error) {
		*calls++
		return k + "-v" + strconv.Itoa(*calls), nil
	})
}

func TestMissThenHit(t *testing.T) {
	clk := &clock{t: time.Unix(0, 0)}
	calls := 0
	c := NewTTLCache(version(&calls), ttl, clk.now)

	if got, _ := c.Load("a"); got != "a-v1" {
		t.Fatalf("Load = %q, want \"a-v1\"", got)
	}
	clk.advance(ttl / 2)
	if got, _ := c.Load("a"); got != "a-v1" {
		t.Fatalf("Load inside the ttl = %q, want the cached \"a-v1\"", got)
	}
	if calls != 1 {
		t.Errorf("origin calls = %d, want 1", calls)
	}
	if c.Hits() != 1 || c.Misses() != 1 {
		t.Errorf("hits, misses = %d, %d, want 1, 1", c.Hits(), c.Misses())
	}
}

func TestEntryExpires(t *testing.T) {
	clk := &clock{t: time.Unix(0, 0)}
	calls := 0
	c := NewTTLCache(version(&calls), ttl, clk.now)

	c.Load("a")
	clk.advance(ttl)
	if got, _ := c.Load("a"); got != "a-v2" {
		t.Errorf("Load at t=ttl = %q, want the reloaded \"a-v2\"", got)
	}
	if calls != 2 {
		t.Errorf("origin calls = %d, want 2", calls)
	}
}

// TestAHotKeyStillExpires is the heart of it: an entry read repeatedly inside its
// window must still expire ttl after the *load*, not ttl after the last read.
func TestAHotKeyStillExpires(t *testing.T) {
	clk := &clock{t: time.Unix(0, 0)}
	calls := 0
	c := NewTTLCache(version(&calls), ttl, clk.now)

	c.Load("a") // loaded at t=0, must expire at t=100ms

	// Read it every 10ms for 90ms: all hits, none of them may extend the entry.
	for range 9 {
		clk.advance(10 * time.Millisecond)
		if got, _ := c.Load("a"); got != "a-v1" {
			t.Fatalf("Load at t=%v = %q, want the cached \"a-v1\"", clk.t.Sub(time.Unix(0, 0)), got)
		}
	}

	clk.advance(20 * time.Millisecond) // t=110ms, past the entry's ttl
	got, _ := c.Load("a")
	if got != "a-v2" {
		t.Errorf("at t=110ms the entry (loaded at t=0, ttl=%v) returned %q; want a reload to \"a-v2\". "+
			"Reading an entry must not renew it — a key read often enough would then never refresh.", ttl, got)
	}
	if calls != 2 {
		t.Errorf("origin calls = %d, want 2", calls)
	}
}

func TestReloadRestartsTheWindow(t *testing.T) {
	clk := &clock{t: time.Unix(0, 0)}
	calls := 0
	c := NewTTLCache(version(&calls), ttl, clk.now)

	c.Load("a")
	clk.advance(ttl) // expires, reloads as a-v2 with a window to t=200ms
	c.Load("a")

	clk.advance(ttl / 2) // t=150ms: still inside the new window
	if got, _ := c.Load("a"); got != "a-v2" {
		t.Errorf("Load at t=150ms = %q, want the cached \"a-v2\"", got)
	}
	clk.advance(ttl / 2) // t=200ms
	if got, _ := c.Load("a"); got != "a-v3" {
		t.Errorf("Load at t=200ms = %q, want the reloaded \"a-v3\"", got)
	}
}

var errBoom = errors.New("boom")

func TestErrorsAreNotCached(t *testing.T) {
	clk := &clock{t: time.Unix(0, 0)}
	calls := 0
	c := NewTTLCache(LoaderFunc(func(k string) (string, error) {
		calls++
		return "", errBoom
	}), ttl, clk.now)

	for range 3 {
		if _, err := c.Load("a"); !errors.Is(err, errBoom) {
			t.Fatalf("Load = %v, want errBoom", err)
		}
	}
	if calls != 3 {
		t.Errorf("origin calls = %d, want 3", calls)
	}
	if c.Len() != 0 {
		t.Errorf("Len() = %d after only failures, want 0", c.Len())
	}
}

func TestKeysAreIndependent(t *testing.T) {
	clk := &clock{t: time.Unix(0, 0)}
	calls := 0
	c := NewTTLCache(version(&calls), ttl, clk.now)

	c.Load("a")
	clk.advance(ttl / 2)
	c.Load("b") // b's window runs to t=150ms

	clk.advance(ttl / 2) // t=100ms: a is expired, b is not
	if got, _ := c.Load("a"); got != "a-v3" {
		t.Errorf("a at t=100ms = %q, want a reload", got)
	}
	if got, _ := c.Load("b"); got != "b-v2" {
		t.Errorf("b at t=100ms = %q, want the cached \"b-v2\"", got)
	}
}

// TestAtScale drives 20k hot keys through a full expiry cycle: every key is read
// many times inside its window, and every key must still reload once past it.
func TestAtScale(t *testing.T) {
	const keys = 20_000

	clk := &clock{t: time.Unix(0, 0)}
	calls := 0
	c := NewTTLCache(LoaderFunc(func(k string) (string, error) {
		calls++
		return fmt.Sprintf("%s@%d", k, clk.t.UnixMilli()), nil
	}), ttl, clk.now)

	load := func() {
		for i := range keys {
			if _, err := c.Load(strconv.Itoa(i)); err != nil {
				t.Fatal(err)
			}
		}
	}

	load() // t=0: all misses
	if calls != keys {
		t.Fatalf("origin calls = %d after the first pass, want %d", calls, keys)
	}

	for range 5 { // reads spread across the window, all hits
		clk.advance(10 * time.Millisecond)
		load()
	}
	if calls != keys {
		t.Fatalf("origin calls = %d during the window, want %d (every read was inside the ttl)", calls, keys)
	}

	clk.advance(ttl) // well past every entry's expiry
	load()
	if calls != 2*keys {
		t.Errorf("origin calls = %d after expiry, want %d: %d hot keys were kept alive by their own reads",
			calls, 2*keys, 2*keys-calls)
	}
	if c.Len() != keys {
		t.Errorf("Len() = %d, want %d", c.Len(), keys)
	}
}
