package symbolcachekeybug

import (
	"strconv"
	"testing"
)

func oneModule() []Module {
	return []Module{{
		Name: "app",
		Base: 0x400000,
		Size: 0x10000,
		Symbols: []Symbol{
			{Offset: 0x00, Name: "app.main"},
			{Offset: 0x10, Name: "app.serve"},
			{Offset: 0x40, Name: "app.handle"},
		},
	}}
}

func twoModules() []Module {
	mods := oneModule()
	return append(mods, Module{
		Name: "runtime",
		Base: 0x900000,
		Size: 0x10000,
		Symbols: []Symbol{
			{Offset: 0x00, Name: "runtime.mstart"},
			{Offset: 0x10, Name: "runtime.gopark"},
			{Offset: 0x40, Name: "runtime.mallocgc"},
		},
	})
}

func TestSingleModuleResolves(t *testing.T) {
	r := NewResolver(oneModule())
	cases := map[uint64]string{
		0x400000: "app.main",
		0x400012: "app.serve",
		0x400041: "app.handle",
	}
	for pc, want := range cases {
		if got := r.Resolve(pc); got != want {
			t.Errorf("Resolve(%#x) = %q, want %q", pc, got, want)
		}
	}
}

func TestUnknownProgramCounter(t *testing.T) {
	r := NewResolver(oneModule())
	if got := r.Resolve(0x1); got != "?" {
		t.Errorf("Resolve(0x1) = %q, want %q", got, "?")
	}
	if got := NewResolver(nil).Resolve(0x400000); got != "?" {
		t.Errorf("Resolve with no modules = %q, want %q", got, "?")
	}
}

func TestCacheServesRepeats(t *testing.T) {
	r := NewResolver(oneModule())
	for i := 0; i < 10; i++ {
		r.Resolve(0x400012)
	}
	hits, misses := r.Stats()
	if misses != 1 {
		t.Errorf("misses = %d, want 1 — the second lookup of a pc must come from the cache", misses)
	}
	if hits != 9 {
		t.Errorf("hits = %d, want 9", hits)
	}
}

func TestTwoModulesAtTheSameOffset(t *testing.T) {
	r := NewResolver(twoModules())
	if got, want := r.Resolve(0x400012), "app.serve"; got != want {
		t.Errorf("Resolve(app+0x12) = %q, want %q", got, want)
	}
	if got, want := r.Resolve(0x900012), "runtime.gopark"; got != want {
		t.Errorf("Resolve(runtime+0x12) = %q, want %q — the cache key does not distinguish two modules at the same offset", got, want)
	}
}

// TestMixedStacksAtScale is the staff dial: a hundred thousand interleaved
// program counters from two modules must each symbolise to their own module's
// function, and the cache must hold one entry per distinct pc.
func TestMixedStacksAtScale(t *testing.T) {
	const n = 100000
	mods := twoModules()
	r := NewResolver(mods)

	distinct := make(map[uint64]bool)
	for i := 0; i < n; i++ {
		off := uint64((i%3)*0x10) + 0x2
		var pc uint64
		var want string
		if i%2 == 0 {
			pc = mods[0].Base + off
			want = []string{"app.main", "app.serve", "app.serve"}[i%3]
		} else {
			pc = mods[1].Base + off
			want = []string{"runtime.mstart", "runtime.gopark", "runtime.gopark"}[i%3]
		}
		distinct[pc] = true
		if got := r.Resolve(pc); got != want {
			t.Fatalf("iteration %d: Resolve(%#x) = %q, want %q — a cached symbol from the other module was returned", i, pc, got, want)
		}
	}
	if got, want := r.CacheLen(), len(distinct); got != want {
		t.Errorf("CacheLen = %d, want %d — distinct program counters are sharing a cache entry", got, want)
	}
}

func TestResolveStack(t *testing.T) {
	r := NewResolver(twoModules())
	got := r.ResolveStack([]uint64{0x400041, 0x900041, 0x400000})
	want := []string{"app.handle", "runtime.mallocgc", "app.main"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("ResolveStack[%d] = %q, want %q — frames from different modules collided in the cache", i, got[i], want[i])
		}
	}
}

func TestManyModulesKeepTheirOwnSymbols(t *testing.T) {
	var mods []Module
	for i := 0; i < 8; i++ {
		mods = append(mods, Module{
			Name:    "mod" + strconv.Itoa(i),
			Base:    uint64(0x100000 * (i + 1)),
			Size:    0x1000,
			Symbols: []Symbol{{Offset: 0x0, Name: "mod" + strconv.Itoa(i) + ".entry"}},
		})
	}
	r := NewResolver(mods)
	for i, m := range mods {
		want := "mod" + strconv.Itoa(i) + ".entry"
		if got := r.Resolve(m.Base + 0x8); got != want {
			t.Errorf("Resolve(%s+0x8) = %q, want %q — every module has a symbol at offset 0 and they are overwriting each other", m.Name, got, want)
		}
	}
}
