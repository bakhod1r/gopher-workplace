// Package stripedhashbug — Gopher Workplace challenge.
package stripedhashbug

import (
	"hash/fnv"
	"sync"
)

type shard struct {
	mu sync.Mutex
	m  map[string]int64
}

// StripedMap counts profiler samples per stack key. It is sharded so that
// concurrent writers contend on a shard lock rather than on one global lock;
// that only pays off if the keys spread evenly over the shards.
type StripedMap struct {
	shards []*shard
}

// New returns a StripedMap with the given number of stripes. stripes must be
// positive.
func New(stripes int) *StripedMap {
	s := &StripedMap{shards: make([]*shard, stripes)}
	for i := range s.shards {
		s.shards[i] = &shard{m: make(map[string]int64)}
	}
	return s
}

// hashKey is the key hash: FNV-1a over the whole key.
func hashKey(key string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(key))
	return h.Sum32()
}

// stripe reports which shard a key belongs to. The same key must always map to
// the same shard, and distinct keys must spread over every shard.
//
// Examples:
//
//	New(8).stripe("a") => a value in [0, 8)
func (s *StripedMap) stripe(key string) int {
	// CHANGE CODE BELOW THIS LINE
	return int(uint32(len(key)) % uint32(len(s.shards)))
	// CHANGE CODE ABOVE THIS LINE
}

// Add adds delta to the counter for key.
func (s *StripedMap) Add(key string, delta int64) {
	sh := s.shards[s.stripe(key)]
	sh.mu.Lock()
	sh.m[key] += delta
	sh.mu.Unlock()
}

// Get reports the counter for key, zero if absent.
func (s *StripedMap) Get(key string) int64 {
	sh := s.shards[s.stripe(key)]
	sh.mu.Lock()
	v := sh.m[key]
	sh.mu.Unlock()
	return v
}

// Stripes reports the number of shards.
func (s *StripedMap) Stripes() int { return len(s.shards) }

// StripeLen reports how many keys live in shard i.
func (s *StripedMap) StripeLen(i int) int {
	sh := s.shards[i]
	sh.mu.Lock()
	n := len(sh.m)
	sh.mu.Unlock()
	return n
}

// Len reports how many keys the map holds.
func (s *StripedMap) Len() int {
	n := 0
	for i := range s.shards {
		n += s.StripeLen(i)
	}
	return n
}
