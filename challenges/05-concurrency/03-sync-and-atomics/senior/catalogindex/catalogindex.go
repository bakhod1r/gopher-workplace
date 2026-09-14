// Package catalogindex — Gopher Workplace challenge.
package catalogindex

import (
	"sort"
	"sync"
)

// Store is the product catalogue plus its inverted index. The two live behind
// separate mutexes because the index is rebuilt by a background job while the
// catalogue keeps taking writes from the import pipeline.
type Store struct {
	catMu   sync.Mutex
	entries map[string]string // sku -> category

	idxMu sync.Mutex
	index map[string][]string // category -> skus
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{
		entries: map[string]string{},
		index:   map[string][]string{},
	}
}

// Put writes a product and updates the index for its category.
//
// Examples:
//
//	s.Put("sku-1", "tools"); s.Category("sku-1")  => "tools"
func (s *Store) Put(sku, category string) {
	s.catMu.Lock()
	defer s.catMu.Unlock()
	s.entries[sku] = category

	s.idxMu.Lock()
	defer s.idxMu.Unlock()
	s.index[category] = append(s.index[category], sku)
}

// Reindex rebuilds the inverted index from the catalogue. The background job
// calls it while the import pipeline keeps writing.
//
// Examples:
//
//	s.Put("sku-1", "tools"); s.Reindex(); s.Skus("tools")  => ["sku-1"]
func (s *Store) Reindex() {
	// CHANGE CODE BELOW THIS LINE
	s.idxMu.Lock()
	defer s.idxMu.Unlock()
	s.catMu.Lock()
	defer s.catMu.Unlock()
	// CHANGE CODE ABOVE THIS LINE

	rebuilt := map[string][]string{}
	for sku, category := range s.entries {
		rebuilt[category] = append(rebuilt[category], sku)
	}
	for _, skus := range rebuilt {
		sort.Strings(skus)
	}
	s.index = rebuilt
}

// Category returns the category of a product.
func (s *Store) Category(sku string) string {
	s.catMu.Lock()
	defer s.catMu.Unlock()
	return s.entries[sku]
}

// Skus returns the products indexed under a category, sorted.
func (s *Store) Skus(category string) []string {
	s.idxMu.Lock()
	defer s.idxMu.Unlock()
	out := append([]string{}, s.index[category]...)
	sort.Strings(out)
	return out
}

// Len reports how many products the catalogue holds.
func (s *Store) Len() int {
	s.catMu.Lock()
	defer s.catMu.Unlock()
	return len(s.entries)
}
