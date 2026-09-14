package mapkeyallocbug

import (
	"strconv"
	"testing"
)

// Kept out of the function bodies so the compiler cannot fold the key away.
var (
	hotRegion = "eu-west"
	hotShard  = 3
)

func TestKeyFormat(t *testing.T) {
	cases := []struct {
		region string
		shard  int
		want   string
	}{
		{"eu-west", 3, "eu-west|3"},
		{"us", 0, "us|0"},
		{"ap-south", 12, "ap-south|12"},
	}
	for _, c := range cases {
		if got := Key(c.region, c.shard); got != c.want {
			t.Errorf("Key(%q, %d) = %q, want %q", c.region, c.shard, got, c.want)
		}
	}
}

func TestPutAndLookup(t *testing.T) {
	tb := NewTable()
	tb.Put("eu-west", 3, 7)
	if v, ok := tb.Lookup("eu-west", 3); !ok || v != 7 {
		t.Errorf("Lookup(eu-west, 3) = %d, %v, want 7, true", v, ok)
	}
	if v, ok := tb.Lookup("eu-west", 4); ok || v != 0 {
		t.Errorf("Lookup(eu-west, 4) = %d, %v, want 0, false", v, ok)
	}
	if tb.Probes() != 2 {
		t.Errorf("Probes = %d, want 2", tb.Probes())
	}
}

func TestDescribe(t *testing.T) {
	if got := Describe("eu-west", 3); got != "region=eu-west shard=3" {
		t.Errorf("Describe = %q, want %q", got, "region=eu-west shard=3")
	}
}

func TestLookupIsAllocationFree(t *testing.T) {
	tb := NewTable()
	tb.Put(hotRegion, hotShard, 7)
	// Warm up so the map is at its steady state before measuring.
	for i := 0; i < 100; i++ {
		tb.Lookup(hotRegion, hotShard)
	}
	avg := testing.AllocsPerRun(500, func() {
		tb.Lookup(hotRegion, hotShard)
	})
	if avg > 0 {
		t.Errorf("AllocsPerRun over one Lookup = %v, want 0 — the composite key is being formatted on every request", avg)
	}
}

func TestMissingLookupIsAllocationFree(t *testing.T) {
	tb := NewTable()
	tb.Put("us", 1, 4)
	for i := 0; i < 100; i++ {
		tb.Lookup(hotRegion, hotShard)
	}
	avg := testing.AllocsPerRun(500, func() {
		tb.Lookup(hotRegion, hotShard)
	})
	if avg > 0 {
		t.Errorf("AllocsPerRun over one missing Lookup = %v, want 0 — a miss must not cost a formatted key either", avg)
	}
}

func TestScaleKeepsKeySemantics(t *testing.T) {
	const n = 100_000
	tb := NewTable()
	for i := 0; i < n; i++ {
		tb.Put("r"+strconv.Itoa(i%7), i, i*3)
	}
	if tb.Len() != n {
		t.Errorf("Len = %d, want %d — the key stopped distinguishing shards", tb.Len(), n)
	}
	for i := 0; i < n; i += 4321 {
		v, ok := tb.Lookup("r"+strconv.Itoa(i%7), i)
		if !ok || v != i*3 {
			t.Errorf("Lookup(r%d, %d) = %d, %v, want %d, true", i%7, i, v, ok, i*3)
		}
	}
}
