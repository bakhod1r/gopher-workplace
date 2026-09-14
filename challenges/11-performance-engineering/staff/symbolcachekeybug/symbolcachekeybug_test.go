package symbolcachekeybug

import (
	"strconv"
	"testing"
	"time"
)

func TestResolveInternsOneSymbol(t *testing.T) {
	c := NewCache()
	s := Symbol{Module: "app", Name: "main.run", Offset: 0x10}
	id := c.Resolve(s)
	if got := c.Resolve(s); got != id {
		t.Errorf("Resolve = %d, want %d — the same symbol must keep one id", got, id)
	}
	if c.Len() != 1 {
		t.Errorf("Len = %d, want 1", c.Len())
	}
}

func TestEmptyCache(t *testing.T) {
	if c := NewCache(); c.Len() != 0 {
		t.Errorf("Len = %d, want 0", c.Len())
	}
}

func TestSameNameInDifferentModulesAreDistinct(t *testing.T) {
	c := NewCache()
	a := c.Resolve(Symbol{Module: "libc.so", Name: "malloc", Offset: 0x20})
	b := c.Resolve(Symbol{Module: "app", Name: "malloc", Offset: 0x40})
	if a == b {
		t.Fatalf("both ids are %d — symbols from different modules must not collide", a)
	}
	if c.Len() != 2 {
		t.Errorf("Len = %d, want 2", c.Len())
	}
	if got := c.Symbol(b).Module; got != "app" {
		t.Errorf("Symbol(%d).Module = %q, want \"app\"", b, got)
	}
}

func TestOffsetDoesNotSplitASymbol(t *testing.T) {
	c := NewCache()
	a := c.Resolve(Symbol{Module: "app", Name: "main.run", Offset: 0x10})
	b := c.Resolve(Symbol{Module: "app", Name: "main.run", Offset: 0x9c})
	if a != b {
		t.Errorf("ids %d and %d differ — two frames inside one function are one symbol", a, b)
	}
}

func TestResolveScales(t *testing.T) {
	const n = 200000
	syms := make([]Symbol, n)
	for i := range syms {
		syms[i] = Symbol{Module: "m" + strconv.Itoa(i%64), Name: "fn" + strconv.Itoa(i), Offset: uint64(i)}
	}
	done := make(chan int, 1)
	go func() {
		c := NewCache()
		for _, s := range syms {
			c.Resolve(s)
		}
		done <- c.Len()
	}()
	select {
	case got := <-done:
		if got != n {
			t.Errorf("Len = %d, want %d", got, n)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("resolving %d symbols did not finish in 3s — lookup must stay constant time", n)
	}
}

func TestResolveHitDoesNotAllocate(t *testing.T) {
	c := NewCache()
	s := Symbol{Module: "libc.so", Name: "malloc", Offset: 0x20}
	c.Resolve(s)
	if got := testing.AllocsPerRun(100, func() { c.Resolve(s) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — a cache hit must not build anything on the heap", got)
	}
}
