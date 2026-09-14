// Package proxyreadonly — Gopher Workplace challenge.
package proxyreadonly

import "errors"

// ErrReadOnly is returned by every mutating call on a read-only proxy.
var ErrReadOnly = errors.New("proxyreadonly: store is read-only")

// Store is the subject: a key/value store that can be read and written.
type Store interface {
	Get(key string) (string, bool)
	Set(key, value string) error
	Delete(key string) error
}

// MapStore is an in-memory Store used as the subject.
type MapStore struct {
	data map[string]string
}

// NewMapStore returns an empty MapStore.
func NewMapStore() *MapStore { return &MapStore{data: make(map[string]string)} }

// Get returns the value stored under key and whether it was present.
func (m *MapStore) Get(key string) (string, bool) {
	v, ok := m.data[key]
	return v, ok
}

// Set stores value under key.
func (m *MapStore) Set(key, value string) error {
	m.data[key] = value
	return nil
}

// Delete removes key. Deleting an absent key is not an error.
func (m *MapStore) Delete(key string) error {
	delete(m.data, key)
	return nil
}

// ReadOnly is a protection proxy: it satisfies Store, forwards reads to the
// wrapped store, and refuses every write without touching the subject.
type ReadOnly struct {
	// TODO(candidate): add the fields the proxy needs.
}

// NewReadOnly returns a read-only proxy in front of next.
//
// Example:
//
//	s := NewMapStore()
//	s.Set("a", "1")
//	p := NewReadOnly(s)
//	p.Get("a")   => "1", true
func NewReadOnly(next Store) *ReadOnly {
	// TODO(candidate): store next so the read path can forward to it.
	panic("not implemented")
}

// Get forwards to the wrapped store and returns its result unchanged, including
// the "not present" case.
//
// Examples:
//
//	p.Get("a")       => "1", true
//	p.Get("missing") => "", false
func (p *ReadOnly) Get(key string) (string, bool) {
	// TODO(candidate): forward the read.
	panic("not implemented")
}

// Set never writes. It returns ErrReadOnly and leaves the wrapped store
// untouched, whatever the key or value.
//
// Example:
//
//	p.Set("a", "9")   => ErrReadOnly, and Get("a") still reports the old value
func (p *ReadOnly) Set(key, value string) error {
	// TODO(candidate): refuse the write.
	panic("not implemented")
}

// Delete never removes anything. It returns ErrReadOnly and leaves the wrapped
// store untouched, even for a key that is not present.
//
// Example:
//
//	p.Delete("a")   => ErrReadOnly, and Get("a") still reports the value
func (p *ReadOnly) Delete(key string) error {
	// TODO(candidate): refuse the delete.
	panic("not implemented")
}
