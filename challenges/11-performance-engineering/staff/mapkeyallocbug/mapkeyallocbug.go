// Package mapkeyallocbug — Gopher Workplace challenge.
package mapkeyallocbug

import (
	"fmt"
	"strconv"
)

// Table is a routing table keyed by a composite of region and shard. The key
// format is fixed and part of the type's contract: "<region>|<shard>".
type Table struct {
	m      map[string]int
	probes int
}

// NewTable builds an empty routing table.
//
// Examples:
//
//	NewTable().Len() => 0
func NewTable() *Table {
	return &Table{m: make(map[string]int)}
}

// Key builds the composite lookup key for a region and shard.
//
// Examples:
//
//	Key("eu-west", 3)  => "eu-west|3"
//	Key("us", 0)       => "us|0"
//	Key("ap-south", 12) => "ap-south|12"
func Key(region string, shard int) string {
	// CHANGE CODE BELOW THIS LINE
	return fmt.Sprintf("%s|%d", region, shard)
	// CHANGE CODE ABOVE THIS LINE
}

// Put records the owner node for a region and shard.
//
// Examples:
//
//	t := NewTable(); t.Put("eu-west", 3, 7); t.Len() => 1
func (t *Table) Put(region string, shard int, node int) {
	t.m[Key(region, shard)] = node
}

// Lookup reports the owner node for a region and shard, and whether the pair
// is present. It runs on every request, so it must not allocate more than the
// composite key itself costs.
//
// Examples:
//
//	t := NewTable(); t.Put("eu-west", 3, 7); t.Lookup("eu-west", 3) => 7, true
//	t := NewTable(); t.Lookup("eu-west", 3)                         => 0, false
func (t *Table) Lookup(region string, shard int) (int, bool) {
	t.probes++
	v, ok := t.m[Key(region, shard)]
	return v, ok
}

// Len reports how many region/shard pairs the table holds.
func (t *Table) Len() int { return len(t.m) }

// Probes reports how many lookups the table has served.
func (t *Table) Probes() int { return t.probes }

// Describe renders a human-readable label for a region and shard. It is used
// by the admin endpoint once a minute and is not on the request path.
//
// Examples:
//
//	Describe("eu-west", 3) => "region=eu-west shard=3"
func Describe(region string, shard int) string {
	return fmt.Sprintf("region=%s shard=%s", region, strconv.Itoa(shard))
}
